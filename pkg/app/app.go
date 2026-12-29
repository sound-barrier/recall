// SPDX-License-Identifier: Apache-2.0

// Package app holds the Recall application core: the App struct that
// ties together settings, persistence, the parser pipeline, and the
// screenshot file watcher.
//
// The package is intentionally split into per-concern files instead of
// one monolith:
//
// Filenames match concerns (`tesseract.go`, `watcher.go`,
// `watcher.go`, `aggregate.go`, …); production code and tests
// are 1:1 sibling files. Screenshot classification lives in
// `parser.ScreenshotType` (pure function over `parser.MatchResult`),
// not in this package.
//
// The split mirrors the existing test-file partition (settings_io_test.go,
// tesseract_version_test.go, watcher_events_test.go, etc.). All the
// methods still hang off the same *App so callers (cmd, wails runtime)
// see one cohesive package; the file boundaries are a navigation aid
// for contributors, not a coupling boundary.
package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"

	"recall/pkg/applog"
	"recall/pkg/db"
	"recall/pkg/profiles"
	"recall/pkg/snapshot"
	"recall/pkg/tesseract"
)

type App struct {
	ctx context.Context
	// bootBackup tracks the boot-time snapshot goroutine, so quitting waits
	// for it (startBootBackup).
	bootBackup sync.WaitGroup
	// settingsMu guards settings. Wails-bound calls, server-mode HTTP
	// handlers, and the watcher/parse goroutines all touch settings
	// concurrently — every access goes through settingsSnapshot /
	// mutateSettings (settings.go).
	settingsMu sync.RWMutex
	settings   Settings
	// profiles tracks the per-installation profile set + which one is
	// active. Initialized in Startup; nil for tests wired via
	// NewWithStore. When nil, dataDir() falls back to appBaseDir() so
	// settings IO still resolves under the test's HOME isolation.
	profiles *Profiles
	// claims is the install-wide screenshot ownership ledger
	// (pkg/profiles/claims.go), opened beside profiles.json in Startup. A
	// screenshot belongs to the first profile that parses it; every other
	// profile skips it. nil for tests wired via NewWithStore, which turns
	// cross-profile ownership off just as a nil profiles turns profiles off.
	claims *profiles.Claims
	// profileOverride is set when the launch carries a --profile=<name>
	// CLI flag; Startup uses it to activate the named profile (creating
	// it if needed) without persisting "this is now the default" — the
	// override is for the single launch only.
	profileOverride string
	// stores holds the persistence layer — *db.SQLStore in production
	// wiring, a fake in tests via NewWithStore. Every read and write leases
	// it through useStore (store_holder.go), so a swap never closes the
	// store under a caller and a caller never sees a nil one.
	stores storeHolder
	// tessStatus is the last result of checkTesseract(). Startup now probes
	// in a BACKGROUND goroutine (so a cold-boot Windows Defender scan can't
	// stall boot), which races with the GetTesseractStatus binding the
	// frontend polls and the parse pre-flight — so every access goes through
	// tessMu via setTessStatus / tessStatusSnapshot. Refreshed on Startup,
	// SetTesseractPath, PickTesseractBinary, ResetTesseractPath, profile swap.
	tessMu     sync.RWMutex
	tessStatus TesseractStatus
	// tessGen counts published statuses; a background probe publishes
	// only while no newer status has landed since it began.
	tessGen uint64
	// File-watch state. watcher is non-nil while the directory is being
	// observed; watchTrigger is the debounced parse trigger (watcher.go)
	// that fires a parse once no new files have appeared for
	// watchDebounce. watchPending counts files the watcher has seen
	// since the last parse run started (the masthead's "watching · N
	// new" dot); watchLastSeen stamps the most recent file event for
	// its tooltip. watchMu guards all of these plus watchedDir.
	watcher       *fsnotify.Watcher
	watchedDir    string
	watchTrigger  debounce
	watchPending  int
	watchLastSeen time.Time
	// watchState is what the watcher is doing (watcher.go); watchRecheck
	// looks for an unavailable folder again, and watchRecheckGen retires a
	// recheck a stop or a newer round replaced.
	watchState      WatchState
	watchRecheck    *time.Timer
	watchRecheckGen uint64
	watchMu         sync.Mutex
	// run is the single-flight run slot (parse_run.go) — held by a parse or
	// by a store swap. runMu is a small lock of its own so CancelParse, the
	// GET /parses/active snapshot and the claim/end transitions never wait
	// on the OCR loop, which holds no lock for its multi-second run.
	runMu sync.Mutex
	run   runSlot
	// SSEHub is non-nil in --server mode. When set, run events
	// are broadcast over SSE instead of (or in addition to) the Wails
	// runtime event bus.
	SSEHub *SSEHub
	// SelfUpdate is the in-app binary self-updater seam, wired by the
	// Wails wrapper (pkg/cmd) only when self-update is possible on this
	// install (desktop, non-dev, non-macOS, writable exe). Nil otherwise
	// — including every server-mode binary — so StartSelfUpdate /
	// RestartToApply and the CanSelfUpdate flag all key off one field.
	// Exported like SSEHub (a setter would join the auto-bound Wails
	// method surface). See pkg/app/selfupdate.go.
	SelfUpdate SelfUpdater
	// selfUpdate is where the self-update pass stands (selfupdate.go),
	// under selfUpdateMu: single-flight for StartSelfUpdate, and the
	// "is anything staged?" RestartToApply asks.
	selfUpdateMu sync.Mutex
	selfUpdate   selfUpdatePhase
	// WindowSize is the desktop window-geometry seam, wired by the Wails
	// wrapper (pkg/cmd) alongside the window itself. Nil in server mode,
	// where there is no window to resize, so ResetWindowSize keys off one
	// field the way SelfUpdate does. See pkg/app/window.go.
	WindowSize WindowSizer
	// TrackerWindow is the pop-out capture tracker (capture_tracker.go),
	// wired by the Wails wrapper like WindowSize. Nil in server mode, where
	// there is no desktop to open a window on.
	TrackerWindow TrackerPopOut
	// coachMu guards coachSlot: the open coaching session and the gated
	// writes in flight (store_holder.go). The session methods take it for
	// write, every mutating orchestrator enters the write gate through it,
	// and the store-teardown paths end the session through it — so a
	// profile swap can never strand a session pointing at another
	// profile's coach rows.
	coachMu   sync.RWMutex
	coachSlot coachSlot
	// hotkey is the global "new match" hotkey Recall holds with the OS
	// (capture.go).
	hotkey hotkeySlot
	// startupErr records a non-recoverable Startup failure (profile
	// init, --profile override, DB-dir create, DB open) without
	// crashing the process. Callers can read it via StartupError()
	// and decide how to surface the message — the Wails wrapper
	// renders a native dialog, the server-mode wrapper exits with
	// the message on stderr. Either way the user sees a real
	// reason instead of a window flash with no log.
	startupErr error
}

func New() *App {
	return &App{run: newRunSlot(time.Now())}
}

// pathIsMissingOrNotADir reports whether `path` is in a state that
// no longer represents a directory. Only ENOENT-style absence or a
// "this is a file, not a dir" mismatch count — a path that exists
// and is a dir but the current process can't enumerate (permission
// denied, network volume unreachable, TCC sandbox declined) returns
// false here.
//
// Used by Startup's validate-and-clear so a transient access issue
// (e.g. a wails-dev rebuild that re-prompts macOS TCC and the user
// dismissed the prompt) doesn't silently wipe a still-valid
// configuration. The user-reported bug shape: "each time I start up
// my app I have to change my screenshot folder" — pre-fix, EPERM
// on the configured dir's Stat path triggered the clear, and the
// next session's GetScreenshotsDir returned "" so the UI showed
// the first-run empty hero again.
//
// The clear-on-ENOENT case is still the original motivation (a
// leaked t.TempDir that got garbage-collected between sessions
// would otherwise persist forever); the "exists-but-unreadable"
// case is what we now preserve.
func pathIsMissingOrNotADir(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		// ENOENT or path-too-long-style absence. errors.Is unwraps
		// PathError so this catches the common "directory was
		// deleted between sessions" shape.
		return errors.Is(err, fs.ErrNotExist)
	}
	return !info.IsDir()
}

// NewWithStore returns an App with its persistence layer pre-wired. Used by
// tests that pass an in-memory fake (or a *db.SQLStore opened at ":memory:").
// Production code paths use New() + Startup() which constructs the SQLStore.
func NewWithStore(s db.Store) *App {
	a := &App{run: newRunSlot(time.Now())}
	if s != nil {
		a.stores.store, a.stores.phase = s, storeOpen
	}
	return a
}

// StartupError returns any non-recoverable failure captured during
// Startup. nil means the app booted cleanly. Surfaces via the Wails
// wrapper's post-Startup dialog + the server-mode wrapper's exit
// path so the user sees a real message instead of a window flash.
func (a *App) StartupError() error { return a.startupErr }

// GetStartupError is the Wails-bound + HTTP-bound view of
// StartupError. Returns the captured message or "" — the empty
// string is the load-bearing default the frontend keys off ("no
// modal needed"). nil-error → "" rather than a sentinel value so
// the JSON wire shape stays a plain string.
//
// Why this exists separately from StartupError(): Wails IPC can't
// transit `error`, and the HTTP layer wants a JSON-friendly string
// anyway. The frontend polls this on mount; non-empty surfaces a
// blocking modal explaining the failure (see App.vue's
// `showStartupErrorModal` watcher).
func (a *App) GetStartupError() string {
	if a.startupErr == nil {
		return ""
	}
	return a.startupErr.Error()
}

// captureFatal records the FIRST startup failure + logs it. Later
// calls are noop'd (the first error is the load-bearing one). The
// caller continues running — degraded state is better than a flash
// crash, and the wrapper renders the captured error after Startup
// returns.
func (a *App) captureFatal(stage string, err error) {
	if a.startupErr != nil {
		return
	}
	a.startupErr = fmt.Errorf("startup: %s: %w", stage, err)
	applog.Subsystem("startup").Error("RECALL STARTUP FAILED", "stage", stage, "err", err)
}

// Startup initializes the app: loads settings, checks Tesseract, opens the
// SQLite database, and starts the metrics/watcher if configured. Called by
// the Wails runtime via OnStartup, or directly by pkg/cmd/server.go in
// headless mode.
//
// Recoverable failures (no profiles dir, --profile target missing, no
// DB dir / DB open failure) are captured via `captureFatal` rather than
// panic-style log.Fatal. The wrapper checks StartupError() after
// Startup returns and surfaces a user-readable dialog (Wails) or
// exits with a clean stderr message (server mode). Previously these
// were silent window-crashes with no log path the user could find.
// saveSettingsBestEffort persists settings, logging (not returning) any
// failure. Used on the best-effort persistence paths — startup defaults,
// profile switches, probe results — where a write failure shouldn't abort
// the operation but must not pass silently.
func (a *App) saveSettingsBestEffort() {
	if err := a.saveSettings(a.settingsSnapshot()); err != nil {
		applog.Subsystem("settings").Warn("persist settings failed", "err", err)
	}
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	// Mirror logs onto disk as early as the install root is knowable —
	// stderr vanishes for a desktop app launched from Finder / the
	// Start menu, and field bug reports need something to attach. The
	// file handle deliberately lives for the process lifetime.
	// Best-effort: a failure (read-only volume, permissions) keeps
	// logging on stderr.
	if _, err := applog.AttachFile(filepath.Join(appBaseDir(), "logs", "recall.log")); err != nil {
		applog.Subsystem("boot").Warn("on-disk log unavailable", "err", err)
	}
	if !a.initProfiles() {
		return
	}
	recoverGameData()
	// Open the store BEFORE resolving settings so the data path (the
	// frontend's GetMatchResults) is never gated on the Tesseract probe.
	// resolveSettings shells out to `tesseract --version`, which — even with
	// its timeout — can take seconds during a cold-boot Windows Defender scan;
	// gating the DB open behind it left the user on a loading screen with no
	// data. openStore depends only on the active profile dir, not on settings.
	if !a.openStore() {
		return
	}
	a.resolveSettings()
	a.bootReAggregate()
	a.startEnabledServices()
	// Detect tesseract off the boot path — the exec can be held for seconds by
	// a cold-boot Windows Defender scan, and it must not stall the UI. The probe
	// publishes its result + emits "tesseract-status" so the engine self-heals.
	if probeTesseractOnStartup {
		go func() {
			defer applog.RecoverPanic("tesseract")
			a.probeTesseractInBackground(a.settingsSnapshot().TesseractPath)
		}()
	}
	// Periodic backup safety net — off the boot path for the same
	// reason as the probe: VACUUM INTO can take seconds on a large
	// history and must not stall first paint. Gated like the probe so
	// Startup-running tests never race the goroutine (backup_scheduler.go).
	if autoBackupOnStartup {
		a.startBootBackup()
	}
}

// startBootBackup takes the boot-time automatic snapshot off the boot path.
// The goroutine is the App's: ServiceShutdown waits for it. It runs inside
// the run slot, so it cannot overlap a restore or a rename of the file it is
// copying; a busy slot skips this round, and the next start (or the next
// parse, which checks due-ness inside its own claim) takes it.
func (a *App) startBootBackup() {
	a.bootBackup.Go(func() {
		defer applog.RecoverPanic("backup")
		err := a.withRunSlot(RunKindBackup, func() error {
			// What a write the last process never finished left behind.
			snapshot.SweepPartials(a.backupsDir())
			a.maybeAutoBackup()
			return nil
		})
		if errors.Is(err, ErrParseInFlight) {
			applog.Subsystem("backup").Info("boot backup skipped; the run slot is busy")
		}
	})
}

// ServiceShutdown is the quit path, for the Wails service lifecycle and the
// server's signal handler alike: a coaching session still open is recorded
// as interrupted rather than left to read as abandoned, and a boot backup
// still writing is waited for rather than cut off mid-file.
func (a *App) ServiceShutdown() error {
	err := a.interruptCoachSession()
	a.bootBackup.Wait()
	return err
}

// initProfiles loads (or initializes) the profile manager — every
// subsequent path (settings.json, db/recall.db, export base dir) hangs off
// the active profile's directory — and applies the CLI --profile override.
// On failure it has already captured the fatal and returns false.
func (a *App) initProfiles() bool {
	mgr, err := LoadProfiles(appBaseDir())
	if err != nil {
		a.captureFatal("profile manager init", err)
		return false
	}
	a.profiles = mgr
	claims, err := profiles.OpenClaims(appBaseDir())
	if err != nil {
		a.captureFatal("screenshot claims ledger init", err)
		return false
	}
	a.claims = claims
	// First start with the ledger: claim what every profile already holds.
	// Not fatal: an unseeded ledger only means a second profile may re-import
	// older screenshots, and the next start retries.
	if err := profiles.SeedClaims(mgr, claims, a.profileScreenshotsDir); err != nil {
		applog.Subsystem("claims").Error("seed claims ledger failed; retrying next start", "err", err)
	}

	// CLI --profile=<name> override (set on the App before Startup by
	// main.go / main_server.go). Auto-creates the named profile if it
	// doesn't exist, then activates it. The activation persists, so a
	// fresh launch without --profile remembers the user's last choice.
	if name := a.profileOverride; name != "" {
		if !a.profiles.Contains(name) {
			if cerr := a.profiles.Create(name); cerr != nil {
				a.captureFatal("create --profile target "+name, cerr)
				return false
			}
		}
		if aerr := a.profiles.Activate(name); aerr != nil {
			a.captureFatal("activate --profile target "+name, aerr)
			return false
		}
	}
	return true
}

// resolveSettings loads settings and resolves the screenshots-folder +
// tesseract paths, persisting platform defaults / clearing stale values.
func (a *App) resolveSettings() {
	changed := false
	resolved := a.mutateSettings(func(s *Settings) {
		*s = a.loadSettings()

		// Validate ScreenshotsDir against the filesystem and clear it
		// when the path is definitively gone (or has become a file
		// where it was a dir). Two real failure modes this catches:
		//   1. A stale t.TempDir() path that leaked into settings.json
		//      from an earlier test run and is now long-deleted.
		//   2. The platform default "screenshots" (a relative path that
		//      `defaultSettings()` returns for first-run wails-dev
		//      ergonomics) which doesn't resolve inside the shipped
		//      Recall.app bundle's cwd.
		// What we DON'T clear: a configured dir that exists but the
		// process can't enumerate (permission denied, TCC sandbox
		// declined, removable / network volume unreachable). Pre-fix
		// this used `isReadableDir` which lumped EPERM in with ENOENT,
		// and a wails-dev rebuild that re-prompted macOS TCC ended up
		// wiping a perfectly-valid configuration on every startup —
		// the user-reported "each time I start up my app I have to
		// change my screenshot folder" regression. Now those transient
		// access issues surface through the layers that need access
		// (watcher fails to start; parse handler returns 4xx; Open
		// button no-ops) instead of silently dropping the setting.
		if s.ScreenshotsDir != "" && pathIsMissingOrNotADir(s.ScreenshotsDir) {
			s.ScreenshotsDir = ""
			changed = true
		}

		// Resolve tesseract — the bundled engine on Windows, whatever was
		// saved; elsewhere the platform default when the user hasn't
		// configured a path, persisted so the value is visible in the
		// Settings → Engine row on first launch. The status check
		// runs regardless; the frontend will render a System Alert banner
		// if the path doesn't resolve to a working binary.
		if path := resolveTesseractPath(s.TesseractPath); path != s.TesseractPath {
			s.TesseractPath = path
			changed = true
		}
	})
	if changed {
		a.saveSettingsBestEffort()
	}
	// Seed a placeholder status so the path/default render on first paint; the
	// real detection runs in the background from Startup (probeTesseractInBackground)
	// so a cold-boot Defender scan can't block boot.
	a.seedTesseractPlaceholder(resolved.TesseractPath)
	tesseract.SetPath(resolved.TesseractPath)

	// First-run auto-probe — if the user hasn't set a screenshots
	// folder yet, walk the platform-specific OW default locations
	// and persist the first match. Silent on no-match; the Settings
	// view has a manual "Detect Overwatch Folder" button for the
	// "I moved my install" case.
	a.autoProbeOnFirstRun()
}

// openStore creates the active profile's db dir and opens the SQLStore (if
// one wasn't injected via NewWithStore). On failure it has already captured
// the fatal and returns false.
func (a *App) openStore() bool {
	dbDir := filepath.Join(a.dataDir(), "db")
	if err := os.MkdirAll(dbDir, 0o700); err != nil {
		a.captureFatal("create db directory "+dbDir, err)
		return false
	}
	if a.stores.isOpen() {
		return true
	}
	s, err := db.NewSQLStore(filepath.Join(dbDir, "recall.db"))
	if err != nil {
		a.captureFatal("open SQLite "+filepath.Join(dbDir, "recall.db"), err)
		return false
	}
	if err := a.stores.open(s); err != nil {
		_ = s.Close()
		a.captureFatal("install SQLite store", err)
		return false
	}
	return true
}

// bootReAggregate walks every screenshot row whose canonical hero/map is
// empty but whose raw OCR is preserved, re-runs the matchers against the
// current heroes.yaml / maps.yaml, and promotes any newly-recognized rows
// to canonical. Cheap (~2–5 s on 500 matches) so it runs unconditionally;
// forward-only by design (pre-feature rows have hero_raw=” and no-op).
func (a *App) bootReAggregate() {
	if n, err := a.reAggregateUnknowns(); err != nil {
		fmt.Fprintf(os.Stderr, "boot re-aggregate failed: %v\n", err)
	} else if n > 0 {
		fmt.Fprintf(os.Stderr, "boot re-aggregate promoted %d previously-unknown hero/map row(s) to canonical\n", n)
	}
}

// startEnabledServices starts what the active profile's settings ask for:
// the file watcher only when the user has explicitly enabled it (off by
// default so the desktop app doesn't watch without consent), and the
// new-match hotkey (on by default; it only listens for one key).
func (a *App) startEnabledServices() {
	if a.settingsSnapshot().WatchEnabled {
		a.startWatching()
	}
	a.applyCaptureHotkey()
	a.applyCaptureTracker()
}
