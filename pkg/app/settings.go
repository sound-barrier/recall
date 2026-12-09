package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Settings is the on-disk JSON config the user persists across runs.
// New user-tweakable knobs can be added as new fields without migration
// (missing fields unmarshal to their zero value — which is exactly the
// default for the boolean toggles).
type Settings struct {
	ScreenshotsDir string `json:"screenshots_dir"`
	TesseractPath  string `json:"tesseract_path"`
	WatchEnabled   bool   `json:"watch_enabled"`
	// ExitOnClose: true quits Recall when the window closes; false (default)
	// hides it to the tray so the folder watcher keeps running. Honored only on
	// Windows/Linux — macOS always stays in the menu bar per platform convention.
	ExitOnClose bool `json:"exit_on_close"`
	// AutoBackupIntervalDays drives the automatic VACUUM INTO snapshots
	// (backup_scheduler.go). 0 = never configured → defaults ON at a
	// week (existing installs get protection without touching Settings);
	// -1 = explicit opt-out; positive = literal days.
	AutoBackupIntervalDays int `json:"auto_backup_interval_days,omitempty"`
	// CoachName is the name this user signs coaching notes with. It lives
	// on the server side of the app, not in a browser preference, because
	// the exported ledger is rendered here and has to carry it.
	CoachName string `json:"coach_name,omitempty"`
	// PlayerID is this install's identity as a PLAYER — a UUID minted once
	// on the first share-with-a-coach export and never rotated, so a
	// coach's notes follow the player across handle changes.
	PlayerID string `json:"player_id,omitempty"`
	// PlayerHandle is the display handle the last share carried. A
	// returning notes file is matched against it, so one written about
	// somebody else is flagged instead of silently accepted.
	PlayerHandle string `json:"player_handle,omitempty"`
	// CaptureHotkey is the global "new match" hotkey (capture.go). nil is
	// never set, which binds DefaultCaptureHotkey; "" is turned off.
	CaptureHotkey *string `json:"capture_hotkey,omitempty"`
	// CaptureTracker is where the current-match checklist shows
	// (capture_tracker.go): "" or "masthead" in the main window, "window"
	// in the pop-out tracker.
	CaptureTracker CaptureTrackerPlacement `json:"capture_tracker,omitempty"`
}

// appBaseDir returns the install-wide base directory. Used by the
// profile manager to root the <base>/profiles/<name>/ tree and by
// pre-Startup tests that haven't loaded profiles. Honors the
// `RECALL_DATA_DIR` env override (set in mise.toml `[env]` to `<repo>/data` so
// `wails dev` keeps its data under the repo for easy inspection);
// falls through to the platform-appropriate user-config directory
// for shipped builds:
//
//	macOS:   ~/Library/Application Support/Recall/
//	Linux:   $XDG_CONFIG_HOME/recall/  (fallback ~/.config/recall/)
//	Windows: %AppData%\Recall\
//
// The env-var path is taken as-is — no platform-name suffix appended —
// so the override is a complete, absolute placement decision.
//
// Every app-data reader and writer resolves through here, which makes it
// the one place a test binary can be stopped from touching real data: in
// one, a base dir outside the OS temp dir panics (refuseRealDataInTests).
func appBaseDir() string {
	dir := resolveAppBaseDir()
	if testing.Testing() {
		refuseRealDataInTests(dir)
	}
	return dir
}

func resolveAppBaseDir() string {
	if dir := os.Getenv("RECALL_DATA_DIR"); dir != "" {
		return dir
	}
	base, err := os.UserConfigDir()
	if err != nil {
		// Should not happen on any supported OS; fall back to ~/.recall.
		home, _ := os.UserHomeDir()
		return filepath.Join(home, ".recall")
	}
	name := "recall"
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		name = "Recall"
	}
	return filepath.Join(base, name)
}

// refuseRealDataInTests panics unless dir is inside the OS temp dir. A
// lefthook pre-push run once rewrote a developer's real settings.json and
// check_state.json from pkg/app's tests; under mise the same tests wrote into
// the repo's dev database instead. A panic is the only signal that cannot be
// missed or swallowed.
func refuseRealDataInTests(dir string) {
	if isUnderTempDir(dir) {
		return
	}
	panic(fmt.Sprintf("recall: a test resolved the app data dir to %q, outside the OS temp dir %q; "+
		"tests must never touch real app data. Isolate the package with "+
		"`func TestMain(m *testing.M) { os.Exit(apptest.Run(m)) }` (recall/pkg/app/apptest), "+
		"or t.Setenv(\"RECALL_DATA_DIR\", t.TempDir()) in the test", dir, os.TempDir()))
}

// isUnderTempDir compares symlink-resolved forms: macOS hands out /var/...
// while the same dir resolves to /private/var/....
func isUnderTempDir(dir string) bool {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(resolveExistingPrefix(os.TempDir()), resolveExistingPrefix(abs))
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// resolveExistingPrefix resolves symlinks in the longest existing ancestor of
// path and rejoins the rest: the data dir usually does not exist until the
// first write creates it.
func resolveExistingPrefix(path string) string {
	var missing []string
	for {
		if resolved, err := filepath.EvalSymlinks(path); err == nil {
			return filepath.Join(append([]string{resolved}, missing...)...)
		}
		parent := filepath.Dir(path)
		if parent == path {
			return filepath.Join(append([]string{path}, missing...)...)
		}
		missing = append([]string{filepath.Base(path)}, missing...)
		path = parent
	}
}

// BaseDir exposes the install-wide base directory to out-of-package
// callers (the dev seed tool at cmd/seed-dev) so they can resolve the
// same profile tree the App opens. Production callers continue to use
// the unexported form.
func BaseDir() string { return appBaseDir() }

// dataDir returns the directory the App reads/writes settings + the
// SQLite DB from. Once profiles have been loaded (Startup), it's the
// active profile's directory under <base>/profiles/<name>/. Before
// that — and in tests that wire an App via NewWithStore without
// running Startup — it falls back to the base dir so settings IO
// stays HOME-isolation friendly.
func (a *App) dataDir() string {
	if a.profiles != nil {
		return a.profiles.ActiveDir()
	}
	return appBaseDir()
}

func (a *App) settingsPath() string {
	return filepath.Join(a.dataDir(), "settings.json")
}

// profileScreenshotsDir reads the screenshots folder from any profile's
// settings.json, active or not. "" when the profile has none configured.
func (a *App) profileScreenshotsDir(profile string) string {
	raw, err := os.ReadFile(filepath.Join(a.profiles.ProfileDir(profile), "settings.json"))
	if err != nil {
		return ""
	}
	return loadSettingsFrom(bytes.NewReader(raw)).ScreenshotsDir
}

func (a *App) loadSettings() Settings {
	raw, err := os.ReadFile(a.settingsPath())
	if err != nil {
		return defaultSettings() // file doesn't exist yet (first run); use defaults
	}
	return loadSettingsFrom(bytes.NewReader(raw))
}

// loadSettingsFrom parses Settings out of an io.Reader, filling defaults for
// any field the JSON didn't set. Malformed JSON falls back to defaults
// entirely — matches the historical "first run / corrupted file is harmless"
// behavior. Split out of loadSettings so tests don't need to round-trip
// through the real settings.json path.
func loadSettingsFrom(r io.Reader) Settings {
	s := defaultSettings()
	raw, err := io.ReadAll(r)
	if err != nil {
		return s
	}
	_ = json.Unmarshal(raw, &s) // ignore malformed JSON; keep defaults
	return s
}

// defaultSettings returns a fresh Settings with first-run defaults
// applied. ScreenshotsDir intentionally stays "" so that
// autoProbeOnFirstRun (called from Startup) actually fires — the
// previous default of the relative literal "screenshots" was a
// wails-dev ergonomic shortcut that silently sabotaged the
// auto-probe (it early-returns on any non-empty value) AND survived
// into the shipped Recall.app where the relative path resolves to
// nothing under the .app bundle's working directory. Startup's
// validate-and-clear step catches any stale absolute value too.
func defaultSettings() Settings {
	return Settings{}
}

// settingsSnapshot returns a copy of the live settings under the read
// lock. Wails-bound calls, server-mode HTTP handlers, and the
// watcher/parse goroutines all read settings concurrently with the
// setters — every read goes through here so a concurrent write can't
// tear a string header mid-read.
func (a *App) settingsSnapshot() Settings {
	a.settingsMu.RLock()
	defer a.settingsMu.RUnlock()
	return a.settings
}

// mutateSettings applies fn to the live settings under the write lock
// and returns the resulting copy — saveSettings takes a value, so
// callers persist the snapshot outside the lock.
func (a *App) mutateSettings(fn func(*Settings)) Settings {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	fn(&a.settings)
	return a.settings
}

func (a *App) saveSettings(s Settings) error {
	if err := os.MkdirAll(filepath.Dir(a.settingsPath()), 0o700); err != nil {
		return err
	}
	b, err := marshalSettings(s)
	if err != nil {
		return err
	}
	// 0o600 (owner-only RW) per gosec G306. settings.json holds
	// user-controlled paths (screenshots dir, tesseract path); no
	// reason for other users on the host to read it.
	return os.WriteFile(a.settingsPath(), b, 0o600)
}

// marshalSettings is the pure JSON-encoding step of saveSettings. Pulled out
// so tests can verify the on-disk shape without touching the filesystem.
func marshalSettings(s Settings) ([]byte, error) {
	return json.MarshalIndent(s, "", "  ")
}
