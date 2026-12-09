package app

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sync"
	"time"

	"recall/pkg/applog"
	"recall/pkg/correlate"
	"recall/pkg/db"
)

// The capture aids. Screenshots still come from the player's own tool (Nvidia,
// Steam, Print Screen); Recall only helps them land in the right match: a
// "new match" marker the correlator never merges across, a checklist of the
// screens the current match has so far, a global hotkey that presses the
// marker without leaving the game, and where that checklist shows (the
// masthead, or a pop-out window for a second screen).

// wallClockLayout is the naive-local axis filename timestamps live on, and so
// the one markers are written and reported on.
const wallClockLayout = "2006-01-02T15:04:05"

// MatchMarker is one "new match" press.
type MatchMarker struct {
	MarkedAt string `json:"marked_at"`
}

// MarkNewMatch records a "new match" press now. Screenshots taken from this
// second on never join a match captured before it. Any parse the watcher is
// holding runs at once, so the checklist catches up without waiting out the
// debounce.
func (a *App) MarkNewMatch() (MatchMarker, error) {
	store, release, err := a.useStoreForWrite()
	if err != nil {
		return MatchMarker{}, err
	}
	defer release()
	now := time.Now()
	if err := store.AddMatchMarker(now); err != nil {
		return MatchMarker{}, fmt.Errorf("record match marker: %w", err)
	}
	marker := MatchMarker{MarkedAt: now.Format(wallClockLayout)}
	a.flushWatchDebounce()
	a.emitMatchMarked(marker)
	return marker, nil
}

// CaptureScreens is which post-match screens a match has: one PERSONAL per
// hero played, so that one is a count.
type CaptureScreens struct {
	Summary  bool `json:"summary"`
	Teams    bool `json:"teams"`
	Personal int  `json:"personal"`
	Rank     bool `json:"rank"`
}

// CaptureChecklist is the current match's screens so far. MarkedAt is the
// latest "new match" press, if any. MatchKey is the match of the latest
// capture at or after it — empty while nothing has been captured since — and
// Screens counts only that match's captures from the marker on.
type CaptureChecklist struct {
	MarkedAt string         `json:"marked_at,omitempty"`
	MatchKey string         `json:"match_key,omitempty"`
	Screens  CaptureScreens `json:"screens"`
}

// GetCaptureChecklist reports the screens of the match being captured now.
func (a *App) GetCaptureChecklist() (CaptureChecklist, error) {
	store, release, err := a.useStore()
	if err != nil {
		return CaptureChecklist{}, err
	}
	defer release()
	snap, err := store.LoadAll()
	if err != nil {
		return CaptureChecklist{}, err
	}
	return checklistFrom(snap), nil
}

// capture is one screenshot row as the checklist sees it.
type capture struct {
	at  time.Time
	key string
	tag func(*CaptureScreens)
}

func checklistFrom(snap db.Screenshots) CaptureChecklist {
	var out CaptureChecklist
	since := time.Time{}
	if n := len(snap.MatchMarkers); n > 0 {
		since = snap.MatchMarkers[n-1]
		out.MarkedAt = since.Format(wallClockLayout)
	}
	captures := capturesSince(snap, since)
	if len(captures) == 0 {
		return out
	}
	latest := slices.MaxFunc(captures, func(x, y capture) int { return x.at.Compare(y.at) })
	out.MatchKey = latest.key
	for _, c := range captures {
		if c.key == latest.key {
			c.tag(&out.Screens)
		}
	}
	return out
}

// capturesSince lists the typed screenshot rows whose filename timestamp is at
// or after since. A row with no readable timestamp has no place on the axis
// and is left out.
func capturesSince(snap db.Screenshots, since time.Time) []capture {
	var out []capture
	add := func(filename, key string, tag func(*CaptureScreens)) {
		at, ok := correlate.ParseFilenameTimestamp(filename)
		if ok && !at.Before(since) {
			out = append(out, capture{at: at, key: key, tag: tag})
		}
	}
	for _, r := range snap.Summaries {
		add(r.Filename, r.MatchKey, func(s *CaptureScreens) { s.Summary = true })
	}
	for _, r := range snap.Teams {
		add(r.Filename, r.MatchKey, func(s *CaptureScreens) { s.Teams = true })
	}
	for _, r := range snap.Personals {
		add(r.Filename, r.MatchKey, func(s *CaptureScreens) { s.Personal++ })
	}
	for _, r := range snap.Ranks {
		add(r.Filename, r.MatchKey, func(s *CaptureScreens) { s.Rank = true })
	}
	return out
}

// ── The global hotkey ─────────────────────────────────────────────────────

// DefaultCaptureHotkey sits in Nvidia's Alt+F family without colliding with
// any of its defaults (Alt+F1–F3, Alt+F9–F10), and two keys clear of Alt+F4.
const DefaultCaptureHotkey = "Alt+F7"

// ErrInvalidHotkey maps to 400: the accelerator is not one Recall can bind.
var ErrInvalidHotkey = errors.New("invalid hotkey")

// ErrHotkeysUnsupported is what a binder answers when this build has no
// global hotkeys at all (server mode: there is no desktop to listen on).
var ErrHotkeysUnsupported = errors.New("global hotkeys are not available in this mode")

// CaptureHotkeyState is what the hotkey is doing now — not what the setting
// asks for.
type CaptureHotkeyState string

const (
	// CaptureHotkeyActive is bound with the OS and listening.
	CaptureHotkeyActive CaptureHotkeyState = "active"
	// CaptureHotkeyOff is turned off in Settings.
	CaptureHotkeyOff CaptureHotkeyState = "off"
	// CaptureHotkeyConflict is set but refused by the OS, usually because
	// another app owns the combination.
	CaptureHotkeyConflict CaptureHotkeyState = "conflict"
	// CaptureHotkeyUnsupported is a build with no desktop to listen on.
	CaptureHotkeyUnsupported CaptureHotkeyState = "unsupported"
)

// CaptureHotkeyStatus is the wire shape of the hotkey setting.
type CaptureHotkeyStatus struct {
	Accelerator string             `json:"accelerator"`
	Default     string             `json:"default"`
	State       CaptureHotkeyState `json:"state"`
}

// hotkeyBinder is the OS's global-hotkey table. Production wires the Wails
// one (app_wails.go); server mode's answers ErrHotkeysUnsupported.
type hotkeyBinder interface {
	Bind(accelerator string, pressed func()) error
	Unbind(accelerator string)
	Bound(accelerator string) bool
}

// hotkeySlot is the binding Recall holds, under its own lock: whether the
// setting has been applied yet, the accelerator it bound (empty when none)
// and the refusal from the last attempt.
type hotkeySlot struct {
	mu      sync.Mutex
	binder  hotkeyBinder
	applied bool
	bound   string
	refused error
}

// GetCaptureHotkey reports the hotkey setting and whether it is listening.
// Boot applies the setting; an App that never booted (tests, an embedder)
// applies it on first ask, so the state reported is one the OS gave.
func (a *App) GetCaptureHotkey() CaptureHotkeyStatus {
	a.hotkey.mu.Lock()
	applied := a.hotkey.applied
	a.hotkey.mu.Unlock()
	if !applied {
		a.applyCaptureHotkey()
	}
	accel := a.configuredCaptureHotkey()
	a.hotkey.mu.Lock()
	defer a.hotkey.mu.Unlock()
	return CaptureHotkeyStatus{Accelerator: accel, Default: DefaultCaptureHotkey, State: a.hotkeyStateLocked(accel)}
}

// SetCaptureHotkey rebinds the hotkey and persists it. The accelerator is
// written as hotkeyPattern spells it; "" turns the hotkey off.
func (a *App) SetCaptureHotkey(accelerator string) (CaptureHotkeyStatus, error) {
	canonical, err := validHotkey(accelerator)
	if err != nil {
		return CaptureHotkeyStatus{}, err
	}
	return a.saveCaptureHotkey(&canonical)
}

// ResetCaptureHotkey restores the default binding.
func (a *App) ResetCaptureHotkey() (CaptureHotkeyStatus, error) {
	return a.saveCaptureHotkey(nil)
}

func (a *App) saveCaptureHotkey(accelerator *string) (CaptureHotkeyStatus, error) {
	snap := a.mutateSettings(func(s *Settings) { s.CaptureHotkey = accelerator })
	if err := a.saveSettings(snap); err != nil {
		return CaptureHotkeyStatus{}, err
	}
	a.applyCaptureHotkey()
	return a.GetCaptureHotkey(), nil
}

func (a *App) configuredCaptureHotkey() string {
	if set := a.settingsSnapshot().CaptureHotkey; set != nil {
		return *set
	}
	return DefaultCaptureHotkey
}

// applyCaptureHotkey makes the OS binding match the setting: the old
// binding goes, the configured one is bound. Called on boot, on a profile
// swap (settings are per profile) and on every change.
func (a *App) applyCaptureHotkey() {
	accel := a.configuredCaptureHotkey()
	a.hotkey.mu.Lock()
	defer a.hotkey.mu.Unlock()
	binder := a.hotkeyBinderLocked()
	a.hotkey.applied = true
	if a.hotkey.bound != "" {
		binder.Unbind(a.hotkey.bound)
		a.hotkey.bound = ""
	}
	a.hotkey.refused = nil
	if accel == "" {
		return
	}
	if err := binder.Bind(accel, a.captureHotkeyPressed); err != nil {
		a.hotkey.refused = err
		if !errors.Is(err, ErrHotkeysUnsupported) {
			applog.Subsystem("hotkey").Warn("could not bind the new-match hotkey", "accelerator", accel, "err", err)
		}
		return
	}
	a.hotkey.bound = accel
}

func (a *App) hotkeyBinderLocked() hotkeyBinder {
	if a.hotkey.binder == nil {
		a.hotkey.binder = platformHotkeys{}
	}
	return a.hotkey.binder
}

// hotkeyStateLocked derives the state. An accepted bind can still be refused
// later — Wails binds a hotkey registered before the app runs at startup and
// drops it on refusal — so Bound is asked every time rather than trusted
// from the bind.
func (a *App) hotkeyStateLocked(accel string) CaptureHotkeyState {
	switch {
	case accel == "":
		return CaptureHotkeyOff
	case errors.Is(a.hotkey.refused, ErrHotkeysUnsupported):
		return CaptureHotkeyUnsupported
	case a.hotkey.refused != nil, a.hotkey.bound != accel, !a.hotkeyBinderLocked().Bound(accel):
		return CaptureHotkeyConflict
	default:
		return CaptureHotkeyActive
	}
}

func (a *App) captureHotkeyPressed() {
	if _, err := a.MarkNewMatch(); err != nil {
		applog.Subsystem("hotkey").Warn("new-match hotkey press not recorded", "err", err)
	}
}

// hotkeyPattern is every accelerator Recall binds, in its one spelling:
// Ctrl, Alt, Shift in that order, then the key. A function key may stand
// alone; a letter or digit needs Ctrl or Alt, because a bare or Shift-only
// one would be taken from every app, the game's chat box included. The
// OpenAPI schema carries the same pattern, so a client can't send a value
// the spec allows and the server refuses.
var hotkeyPattern = regexp.MustCompile(
	`^((Ctrl\+)?(Alt\+)?(Shift\+)?F([1-9]|1[0-9]|2[0-4])|(Ctrl\+(Alt\+)?(Shift\+)?|Alt\+(Shift\+)?)[A-Z0-9])$`)

// validHotkey checks an accelerator against hotkeyPattern. "" is valid and
// means off.
func validHotkey(accelerator string) (string, error) {
	if accelerator != "" && !hotkeyPattern.MatchString(accelerator) {
		return "", fmt.Errorf("%w: %q", ErrInvalidHotkey, accelerator)
	}
	return accelerator, nil
}

// CaptureTrackerPlacement is where the current-match checklist shows.
type CaptureTrackerPlacement string

const (
	// CaptureTrackerMasthead is the strip in the main window's masthead,
	// the default: it works on one screen and opens nothing unasked.
	CaptureTrackerMasthead CaptureTrackerPlacement = "masthead"
	// CaptureTrackerWindow is the small always-on-top pop-out, for a
	// player who parks it on a second screen.
	CaptureTrackerWindow CaptureTrackerPlacement = "window"
)

// ErrInvalidTrackerPlacement maps to 400: neither masthead nor window.
var ErrInvalidTrackerPlacement = errors.New("invalid capture tracker placement")

// ErrTrackerWindowUnsupported maps to 409: this build has no desktop to
// open the pop-out on (server mode).
var ErrTrackerWindowUnsupported = errors.New("the pop-out tracker needs the desktop app")

// TrackerPopOut is the pop-out window. Production wires the Wails one
// (pkg/cmd); both calls must be safe when the window is already in that state.
type TrackerPopOut interface {
	Show()
	Close()
}

// CaptureTrackerStatus is the wire shape of the placement setting.
type CaptureTrackerStatus struct {
	Placement       CaptureTrackerPlacement `json:"placement"`
	WindowSupported bool                    `json:"window_supported"`
}

// GetCaptureTracker reports where the checklist shows and whether this build
// can pop it out.
func (a *App) GetCaptureTracker() CaptureTrackerStatus {
	return CaptureTrackerStatus{Placement: a.configuredCaptureTracker(), WindowSupported: a.TrackerWindow != nil}
}

// SetCaptureTracker moves the checklist, persists the choice, and opens or
// closes the pop-out to match.
func (a *App) SetCaptureTracker(placement CaptureTrackerPlacement) (CaptureTrackerStatus, error) {
	switch {
	case placement != CaptureTrackerMasthead && placement != CaptureTrackerWindow:
		return CaptureTrackerStatus{}, fmt.Errorf("%w: %q", ErrInvalidTrackerPlacement, placement)
	case placement == CaptureTrackerWindow && a.TrackerWindow == nil:
		return CaptureTrackerStatus{}, ErrTrackerWindowUnsupported
	}
	snap := a.mutateSettings(func(s *Settings) { s.CaptureTracker = placement })
	if err := a.saveSettings(snap); err != nil {
		return CaptureTrackerStatus{}, err
	}
	a.applyCaptureTracker()
	status := a.GetCaptureTracker()
	a.emitCaptureTrackerChanged(status)
	return status, nil
}

// TrackerWindowClosed is the pop-out's close button: the checklist goes back
// to the masthead rather than vanishing until someone finds the setting.
func (a *App) TrackerWindowClosed() {
	if _, err := a.SetCaptureTracker(CaptureTrackerMasthead); err != nil {
		applog.Subsystem("tracker").Warn("could not return the checklist to the masthead", "err", err)
	}
}

func (a *App) configuredCaptureTracker() CaptureTrackerPlacement {
	if a.settingsSnapshot().CaptureTracker == CaptureTrackerWindow && a.TrackerWindow != nil {
		return CaptureTrackerWindow
	}
	return CaptureTrackerMasthead
}

// applyCaptureTracker makes the pop-out match the setting. Called on boot,
// on a profile swap (settings are per profile) and on every change.
func (a *App) applyCaptureTracker() {
	if a.TrackerWindow == nil {
		return
	}
	if a.configuredCaptureTracker() == CaptureTrackerWindow {
		a.TrackerWindow.Show()
		return
	}
	a.TrackerWindow.Close()
}
