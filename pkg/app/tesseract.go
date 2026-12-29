package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"recall/pkg/tesseract"
)

// tesseractProbeTimeout bounds the `tesseract --version` exec so a held or
// badly-slow probe can never stall Startup. On Windows, Defender real-time-scans
// a freshly-accessed .exe the first time it runs after a cold boot, which used
// to hang the whole app boot (the exec had no deadline). A package var so tests
// can shorten it.
var tesseractProbeTimeout = 10 * time.Second

// TesseractState is where detection of the configured binary stands.
type TesseractState string

const (
	// TesseractProbing has no answer yet: the boot-time probe is still out.
	// Not the same as unavailable — the engine-offline halt waits for it.
	TesseractProbing TesseractState = "probing"
	// TesseractReady ran and reported a version.
	TesseractReady TesseractState = "ready"
	// TesseractUnavailable is missing, would not run, or is not Tesseract.
	TesseractUnavailable TesseractState = "unavailable"
)

// TesseractStatus describes whether the configured tesseract binary
// resolves to a working executable. The frontend renders the System
// Alert banner and the Engine setting state from this struct. Found is
// State == TesseractReady, kept for the many readers that only ask that.
type TesseractStatus struct {
	State     TesseractState `json:"state"`
	Path      string         `json:"path"`
	Found     bool           `json:"found"`
	Version   string         `json:"version"`
	Supported bool           `json:"supported"`
	Error     string         `json:"error"`
	Default   string         `json:"default"`
	// Platform is the host's runtime.GOOS value ("darwin", "linux",
	// "windows", "freebsd", …). Surfaced so the frontend can render
	// only the install-path guidance that matches where the server
	// is actually running, instead of listing all three OSes in one
	// paragraph (the earlier shape was confusing to non-technical
	// users). Pure passthrough — no normalization, no validation.
	Platform string `json:"platform"`
	// Bundled is true where Recall always runs the Tesseract its installer
	// ships (Windows): the path cannot be changed, so the Engine setting
	// offers no picker.
	Bundled bool `json:"bundled"`
}

// ErrInvalidTesseractPath is returned when a user-supplied path to the
// Tesseract binary fails format validation (empty, contains disallowed
// characters, not absolute, or wrong basename). Mapped to 400 by the
// HTTP layer for the same reason as ErrInvalidScreenshotsDir.
var ErrInvalidTesseractPath = errors.New("tesseract path is invalid")

// ErrTesseractBundled is returned when something tries to point Recall at
// another Tesseract on a platform that always runs the bundled one. 409 over
// HTTP: the request is well-formed, the platform just does not take it.
var ErrTesseractBundled = errors.New("this platform always uses the Tesseract bundled with Recall")

// hostGOOS is runtime.GOOS, a var so tests can take the Windows branch on any
// host.
var hostGOOS = runtime.GOOS

// tesseractBundled reports whether this platform always runs the Tesseract
// the installer puts beside Recall.exe. Windows is the only platform Recall
// ships for, and that build is the one the parser is tested against; macOS
// and Linux are development hosts and keep a configurable engine.
func tesseractBundled() bool { return hostGOOS == "windows" }

func bundledTesseractPath() string {
	return hostSearchRoots().exeDir + `\tesseract\tesseract.exe`
}

// resolveTesseractPath is the engine Recall runs, given the saved setting:
// always the bundled one where tesseractBundled, otherwise the saved path or,
// when none is saved, the platform default.
func resolveTesseractPath(saved string) string {
	switch {
	case tesseractBundled():
		return bundledTesseractPath()
	case saved == "":
		return defaultTesseractPath()
	default:
		return saved
	}
}

// defaultTesseractPath returns the first well-known install location that
// exists on this machine, from the same list the Detect button walks: on
// Windows the copy the installer bundles beside Recall.exe comes first. It
// falls through to whatever is on PATH, then to the list's first entry as a
// hint of where Tesseract was expected.
func defaultTesseractPath() string {
	candidates := tesseractProbeCandidates(hostGOOS, hostSearchRoots())
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	if p, err := exec.LookPath("tesseract"); err == nil {
		return p
	}
	if len(candidates) > 0 {
		return candidates[0]
	}
	return "tesseract"
}

// checkTesseract runs `<path> --version` and parses the output. On
// success returns the version string (e.g. "5.4.1"); on failure
// populates the Error field with a human-readable explanation suitable
// for surfacing directly in the UI banner.
func checkTesseract(path string) TesseractStatus {
	s := TesseractStatus{
		State:    TesseractUnavailable,
		Path:     path,
		Default:  defaultTesseractPath(),
		Platform: hostGOOS,
		Bundled:  tesseractBundled(),
	}
	if path == "" {
		s.Error = "Tesseract path is empty — pick the binary in Settings → Engine."
		return s
	}
	ctx, cancel := context.WithTimeout(context.Background(), tesseractProbeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--version")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	tesseract.HideWindow(cmd) // no-op off Windows; suppresses console flash on Windows
	if err := cmd.Run(); err != nil {
		// A deadline almost always means the OS is holding the exec — on
		// Windows, Defender scans a freshly-accessed .exe after a cold boot.
		// Surface it as a transient, retryable state, NOT "broken binary".
		if ctx.Err() == context.DeadlineExceeded {
			s.Error = fmt.Sprintf("Verifying Tesseract at %s timed out after %s — your OS may be scanning the binary after a restart. Re-open Settings → Engine to retry.", path, tesseractProbeTimeout)
			return s
		}
		// Distinguish "file doesn't exist" from "ran but failed".
		if _, statErr := os.Stat(path); statErr != nil {
			s.Error = missingEngineMessage(path)
		} else {
			s.Error = fmt.Sprintf("Could not run %s: %v", path, err)
		}
		return s
	}
	version, supported, vErr := parseTesseractVersion(stdout.String(), stderr.String())
	if vErr != "" {
		s.Error = vErr
		return s
	}
	s.State = TesseractReady
	s.Found = true
	s.Version = version
	s.Supported = supported
	return s
}

// missingEngineMessage says what to do when nothing exists at path: the
// bundled engine comes back with the installer, any other is the user's to
// install or point at.
func missingEngineMessage(path string) string {
	if tesseractBundled() {
		return fmt.Sprintf("Recall's bundled Tesseract is missing from %s. Reinstall Recall to restore it.", path)
	}
	return fmt.Sprintf("Nothing exists at %s. Install Tesseract or change the path in Settings → Engine.", path)
}

// parseTesseractVersion extracts the version string from `tesseract --version`
// output. The binary writes its banner to stderr on most builds, stdout on
// others — both are concatenated to be channel-agnostic. Returns:
//   - version: the parsed version (e.g. "5.5.0")
//   - supported: true only for major version 5 (the parser was tuned against
//     it; 3.x and 4.x routinely misread the post-match UI font)
//   - msg: non-empty diagnostic when the output doesn't look like a Tesseract
//     banner. Empty when the parse succeeded.
//
// Splitting this out of checkTesseract makes the pure parsing testable
// without shelling out to a real binary.
func parseTesseractVersion(stdout, stderr string) (version string, supported bool, msg string) {
	output := stdout + stderr
	first := strings.TrimSpace(strings.SplitN(output, "\n", 2)[0])
	if !strings.HasPrefix(strings.ToLower(first), "tesseract") {
		return "", false, "Binary at that path doesn't identify as Tesseract: " + first
	}
	v := strings.TrimSpace(strings.TrimPrefix(first, "tesseract"))
	v = strings.TrimSpace(strings.TrimPrefix(v, "v"))
	// Only major version 5 is officially supported. 3.x and 4.x may produce
	// incorrect OCR output with the current parser logic.
	major, _, _ := strings.Cut(v, ".")
	return v, major == "5", ""
}

// tesseractProbeRetries / RetryDelay bound the background re-probe. A cold-boot
// Windows Defender scan can hold the first `tesseract --version` for seconds;
// Startup probes off-goroutine and retries the "binary exists but didn't run"
// case until it runs, so the engine self-heals without an app restart.
const tesseractProbeRetries = 5

var tesseractProbeRetryDelay = 2 * time.Second

// probeTesseractOnStartup gates Startup's background probe goroutine. OFF by
// default: tests AND the HTTP server both call Startup with a plain
// context.Background(), and the probe's "tesseract-status" emit would call
// wruntime.EventsEmit on that — which the Wails runtime answers by FATALLY
// exiting the process (not a recoverable panic). Only the entry points whose
// emit path is safe opt in via EnableTesseractProbeOnStartup: the desktop
// (RunWails, real lifecycle context) and every server entry point (RunServer,
// SSE-only emit). The probe logic is covered directly in tests.
var probeTesseractOnStartup = false

// EnableTesseractProbeOnStartup opts this process into the cold-boot-safe
// background engine probe. Call once, before Startup runs.
func EnableTesseractProbeOnStartup() { probeTesseractOnStartup = true }

// setTessStatus publishes a status that supersedes any probe still out.
func (a *App) setTessStatus(s TesseractStatus) {
	a.tessMu.Lock()
	a.tessGen++
	a.tessStatus = s
	a.tessMu.Unlock()
}

// beginTessProbe starts a probe round, superseding any earlier one, and
// returns the generation its results must carry.
func (a *App) beginTessProbe() uint64 {
	a.tessMu.Lock()
	defer a.tessMu.Unlock()
	a.tessGen++
	return a.tessGen
}

// publishTessProbe records a probe's result unless something newer —
// another probe, a path the user set — has been published since the probe
// began. It reports whether the result still stood.
func (a *App) publishTessProbe(gen uint64, s TesseractStatus) bool {
	a.tessMu.Lock()
	defer a.tessMu.Unlock()
	if gen != a.tessGen {
		return false
	}
	a.tessStatus = s
	return true
}

// seedTesseractPlaceholder publishes "still checking" for path, so the
// path and default render on first paint while the probe is out.
func (a *App) seedTesseractPlaceholder(path string) {
	a.setTessStatus(TesseractStatus{State: TesseractProbing, Path: path, Default: defaultTesseractPath()})
}

func (a *App) tessStatusSnapshot() TesseractStatus {
	a.tessMu.RLock()
	defer a.tessMu.RUnlock()
	return a.tessStatus
}

// probeTesseractInBackground runs detection off the Startup goroutine (so boot
// never blocks on the exec) and retries the transient exists-but-couldn't-run
// case, publishing the status + emitting a "tesseract-status" event each pass
// so the frontend's System Alert clears once the binary becomes runnable. The
// round ends — no publish, no emit, no further retry — the moment anything
// newer is published.
func (a *App) probeTesseractInBackground(path string) {
	gen := a.beginTessProbe()
	for attempt := 0; ; attempt++ {
		s := checkTesseract(path)
		if !a.publishTessProbe(gen, s) {
			return
		}
		a.emitTesseractStatus(s)
		if s.Found || attempt >= tesseractProbeRetries {
			return
		}
		// A missing path or a non-tesseract binary won't fix itself — only the
		// "it's there but the OS wouldn't run it yet" case is worth retrying.
		if _, err := os.Stat(path); err != nil {
			return
		}
		time.Sleep(tesseractProbeRetryDelay)
	}
}

// GetTesseractStatus returns the cached result of the last detection
// run (refreshed on Startup + any path-changing call). Cheap — does not
// re-shell out to tesseract.
//
// Platform is always populated even when no detection has run yet, so
// the frontend's per-OS Engine description branch in SettingsEngine.vue
// has a value to switch on during the first paint (before the Startup
// background probe lands).
func (a *App) GetTesseractStatus() TesseractStatus {
	s := a.tessStatusSnapshot()
	if s.Platform == "" {
		s.Platform = hostGOOS
	}
	s.Bundled = tesseractBundled()
	if s.State == "" {
		s.State = TesseractProbing
	}
	return s
}

// SetTesseractPath persists a user-typed or user-picked path, re-runs
// detection, and rewires the parser to use the new binary. The path is
// validated for shape (absolute, no shell metacharacters, basename must
// be `tesseract` or `tesseract.exe`) so the value reaching exec.Command
// downstream is sanitized — see validateTesseractPath. The returned
// status reflects the new state so the frontend can refresh the Engine
// row + System Alert without a follow-up call.
func (a *App) SetTesseractPath(path string) (TesseractStatus, error) {
	if tesseractBundled() {
		return a.GetTesseractStatus(), ErrTesseractBundled
	}
	cleaned, err := validateTesseractPath(path)
	if err != nil {
		// Reflect the validation error in the status so the frontend's
		// System Alert banner shows what went wrong without an extra
		// round-trip — this mirrors how checkTesseract surfaces failures.
		s := TesseractStatus{
			State:   TesseractUnavailable,
			Path:    strings.TrimSpace(path),
			Default: defaultTesseractPath(),
			Error:   err.Error(),
		}
		a.setTessStatus(s)
		return s, err
	}
	snap := a.mutateSettings(func(s *Settings) { s.TesseractPath = cleaned })
	if err := a.saveSettings(snap); err != nil {
		return a.tessStatusSnapshot(), err
	}
	s := checkTesseract(cleaned)
	a.setTessStatus(s)
	tesseract.SetPath(cleaned)
	return s, nil
}

// ResetTesseractPath restores the platform default and re-validates. Where
// the engine is bundled, that is the bundled engine, so it re-checks it.
// The default path is produced internally by defaultTesseractPath() and
// is therefore trusted — we bypass validateTesseractPath here so that
// unusual platforms where the fallback is the bare command "tesseract"
// (non-absolute) still flow through to checkTesseract, which will
// surface a clean "not found" error to the UI.
func (a *App) ResetTesseractPath() (TesseractStatus, error) {
	path := resolveTesseractPath("")
	snap := a.mutateSettings(func(s *Settings) { s.TesseractPath = path })
	if err := a.saveSettings(snap); err != nil {
		return a.tessStatusSnapshot(), err
	}
	s := checkTesseract(path)
	a.setTessStatus(s)
	tesseract.SetPath(path)
	return s, nil
}

// validateTesseractPath enforces a strict shape on the user-supplied
// path to the Tesseract binary: only filesystem-safe characters, in
// canonical form, absolute, with basename `tesseract` or `tesseract.exe`.
// Returns the sanitized path; callers must use the returned value rather
// than the raw input for downstream exec.Command / os.Stat calls so the
// sanitized form is what reaches the syscall.
//
// The basename restriction prevents the endpoint from being abused to
// execute arbitrary binaries — `PUT /api/v1/settings/tesseract` was the
// path CodeQL flagged as a command-injection sink, and pinning the
// basename reduces the attack surface to "swap which Tesseract is used."
func validateTesseractPath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("%w: path is empty", ErrInvalidTesseractPath)
	}
	if !safePathChars.MatchString(path) {
		return "", fmt.Errorf("%w: %s: contains disallowed characters", ErrInvalidTesseractPath, path)
	}
	cleaned := filepath.Clean(path)
	if cleaned != path {
		return "", fmt.Errorf("%w: %s: path is not in canonical form", ErrInvalidTesseractPath, path)
	}
	if !filepath.IsAbs(cleaned) {
		return "", fmt.Errorf("%w: %s: must be an absolute path", ErrInvalidTesseractPath, path)
	}
	base := filepath.Base(cleaned)
	if base != "tesseract" && base != "tesseract.exe" {
		return "", fmt.Errorf("%w: %s: basename must be 'tesseract' or 'tesseract.exe'", ErrInvalidTesseractPath, path)
	}
	return cleaned, nil
}
