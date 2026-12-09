package app_test

import (
	"errors"
	"testing"
	"time"

	"recall/pkg/app"
	"recall/pkg/db"
	"recall/pkg/db/dbtest"
)

// The capture aids: the "new match" marker, the checklist of the current
// match's screens, and the global hotkey that presses the marker.

// fakeHotkeys stands in for the OS: it binds whatever it is not told to
// refuse, and keeps each binding's callback so a test can press the key.
type fakeHotkeys struct {
	refuse      error
	unsupported bool
	bound       map[string]func()
}

func (f *fakeHotkeys) Bind(accelerator string, pressed func()) error {
	if f.unsupported {
		return app.ErrHotkeysUnsupported
	}
	if f.refuse != nil {
		return f.refuse
	}
	if f.bound == nil {
		f.bound = map[string]func(){}
	}
	f.bound[accelerator] = pressed
	return nil
}

func (f *fakeHotkeys) Unbind(accelerator string) { delete(f.bound, accelerator) }

func (f *fakeHotkeys) Bound(accelerator string) bool { _, ok := f.bound[accelerator]; return ok }

func nvidiaShot(clock string) string {
	return "Overwatch 2 Screenshot 2026.07.01 - " + clock + ".00.png"
}

func wallClockAt(t *testing.T, s string) time.Time {
	t.Helper()
	at, err := time.Parse("2006-01-02T15:04:05", s)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

func TestMarkNewMatch_RecordsTheWallClockInstant(t *testing.T) {
	store := dbtest.New()
	a := app.NewWithStore(store)
	before := time.Now()
	marked, err := a.MarkNewMatch()
	mustNoErr(t, err)

	snap, err := store.LoadAll()
	mustNoErr(t, err)
	if len(snap.MatchMarkers) != 1 {
		t.Fatalf("markers = %v, want one", snap.MatchMarkers)
	}
	wall := before.Format("2006-01-02T15:04:05")
	if got := snap.MatchMarkers[0].Format("2006-01-02T15:04:05"); got < wall {
		t.Errorf("marker %s is earlier than the press at %s local", got, wall)
	}
	if marked.MarkedAt != snap.MatchMarkers[0].Format("2006-01-02T15:04:05") {
		t.Errorf("MarkedAt = %q, want the stored marker %s", marked.MarkedAt, snap.MatchMarkers[0])
	}
}

func seededCaptures() *dbtest.Fake {
	store := dbtest.New()
	store.Summaries = []db.SummaryRow{
		{Filename: nvidiaShot("13.20.00"), MatchKey: "match-old"},
		{Filename: nvidiaShot("14.00.00"), MatchKey: "match-new"},
	}
	store.Teams = []db.TeamsRow{{Filename: nvidiaShot("14.00.20"), MatchKey: "match-new"}}
	store.Personals = []db.PersonalRow{
		{Filename: nvidiaShot("14.00.40"), MatchKey: "match-new", Hero: "lucio"},
		{Filename: nvidiaShot("14.00.50"), MatchKey: "match-new", Hero: "juno"},
	}
	store.Ranks = []db.RankRow{{Filename: nvidiaShot("13.21.00"), MatchKey: "match-old"}}
	return store
}

func TestCaptureChecklist_ReportsTheScreensOfTheLatestMatch(t *testing.T) {
	a := app.NewWithStore(seededCaptures())
	got, err := a.GetCaptureChecklist()
	mustNoErr(t, err)
	want := app.CaptureChecklist{
		MatchKey: "match-new",
		Screens:  app.CaptureScreens{Summary: true, Teams: true, Personal: 2},
	}
	if got != want {
		t.Fatalf("checklist = %+v, want %+v", got, want)
	}
}

func TestCaptureChecklist_IsEmptyOnceANewMatchIsMarked(t *testing.T) {
	store := seededCaptures()
	store.MatchMarkers = []time.Time{wallClockAt(t, "2026-07-01T14:05:00")}
	a := app.NewWithStore(store)
	got, err := a.GetCaptureChecklist()
	mustNoErr(t, err)
	want := app.CaptureChecklist{MarkedAt: "2026-07-01T14:05:00"}
	if got != want {
		t.Fatalf("checklist = %+v, want %+v (nothing captured since the marker)", got, want)
	}
}

func TestCaptureChecklist_FillsFromCapturesAfterTheMarker(t *testing.T) {
	store := seededCaptures()
	store.MatchMarkers = []time.Time{wallClockAt(t, "2026-07-01T14:00:30")}
	a := app.NewWithStore(store)
	got, err := a.GetCaptureChecklist()
	mustNoErr(t, err)
	// The rows after the marker are what the checklist reports on, even
	// though an older parse filed them under the match from before it.
	want := app.CaptureChecklist{
		MarkedAt: "2026-07-01T14:00:30",
		MatchKey: "match-new",
		Screens:  app.CaptureScreens{Personal: 2},
	}
	if got != want {
		t.Fatalf("checklist = %+v, want %+v", got, want)
	}
}

func TestCaptureChecklist_EmptyStoreHasNothingToReport(t *testing.T) {
	a := app.NewWithStore(dbtest.New())
	got, err := a.GetCaptureChecklist()
	mustNoErr(t, err)
	if got != (app.CaptureChecklist{}) {
		t.Fatalf("checklist = %+v, want empty", got)
	}
}

func hotkeyApp(t *testing.T, hotkeys *fakeHotkeys) (*app.App, *dbtest.Fake) {
	t.Helper()
	isolateInstall(t)
	store := dbtest.New()
	a := app.NewWithStore(store)
	a.UseHotkeysForTest(hotkeys)
	return a, store
}

func TestCaptureHotkey_DefaultsToAltF7AndBindsIt(t *testing.T) {
	hotkeys := &fakeHotkeys{}
	a, _ := hotkeyApp(t, hotkeys)
	got := a.GetCaptureHotkey()
	if got.Accelerator != "Alt+F7" || got.State != app.CaptureHotkeyActive {
		t.Fatalf("status = %+v, want Alt+F7 active", got)
	}
	if !hotkeys.Bound("Alt+F7") {
		t.Fatal("Alt+F7 was not bound with the OS")
	}
}

func TestCaptureHotkey_PressingItMarksANewMatch(t *testing.T) {
	hotkeys := &fakeHotkeys{}
	a, store := hotkeyApp(t, hotkeys)
	_ = a
	hotkeys.bound["Alt+F7"]()
	snap, err := store.LoadAll()
	mustNoErr(t, err)
	if len(snap.MatchMarkers) != 1 {
		t.Fatalf("markers after a press = %v, want one", snap.MatchMarkers)
	}
}

func TestCaptureHotkey_RebindPersistsAndMovesTheBinding(t *testing.T) {
	hotkeys := &fakeHotkeys{}
	a, _ := hotkeyApp(t, hotkeys)
	got, err := a.SetCaptureHotkey("Ctrl+Shift+F8")
	mustNoErr(t, err)
	if got.Accelerator != "Ctrl+Shift+F8" || got.State != app.CaptureHotkeyActive {
		t.Fatalf("status = %+v, want Ctrl+Shift+F8 active", got)
	}
	if hotkeys.Bound("Alt+F7") || !hotkeys.Bound("Ctrl+Shift+F8") {
		t.Fatalf("bindings = %v, want only Ctrl+Shift+F8", hotkeys.bound)
	}
	if saved := app.LoadSettings(a).CaptureHotkey; saved == nil || *saved != "Ctrl+Shift+F8" {
		t.Fatalf("persisted capture_hotkey = %v, want Ctrl+Shift+F8", saved)
	}
}

func TestCaptureHotkey_EmptyTurnsItOffAndResetRestoresTheDefault(t *testing.T) {
	hotkeys := &fakeHotkeys{}
	a, _ := hotkeyApp(t, hotkeys)
	off, err := a.SetCaptureHotkey("")
	mustNoErr(t, err)
	if off.Accelerator != "" || off.State != app.CaptureHotkeyOff || len(hotkeys.bound) != 0 {
		t.Fatalf("status = %+v, bindings = %v; want off and unbound", off, hotkeys.bound)
	}
	reset, err := a.ResetCaptureHotkey()
	mustNoErr(t, err)
	if reset.Accelerator != "Alt+F7" || reset.State != app.CaptureHotkeyActive {
		t.Fatalf("status after reset = %+v, want Alt+F7 active", reset)
	}
}

func TestCaptureHotkey_RejectsWhatCannotBeAGlobalHotkey(t *testing.T) {
	a, _ := hotkeyApp(t, &fakeHotkeys{})
	for _, bad := range []string{
		"Q", "Shift+Q", "Ctrl+Alt", "Hyper+F1", "Ctrl+Ctrl+F1", "Alt+F25", "Alt+F0", "Alt+Tab",
		// One spelling only: the client sends what the pattern names.
		"alt+f7", "Shift+Ctrl+F8", " Alt+F7",
	} {
		if _, err := a.SetCaptureHotkey(bad); !errors.Is(err, app.ErrInvalidHotkey) {
			t.Errorf("SetCaptureHotkey(%q) err = %v, want ErrInvalidHotkey", bad, err)
		}
	}
	if got := a.GetCaptureHotkey().Accelerator; got != "Alt+F7" {
		t.Errorf("accelerator after refusals = %q, want Alt+F7 untouched", got)
	}
}

func TestCaptureHotkey_AcceptsABareFunctionKey(t *testing.T) {
	a, _ := hotkeyApp(t, &fakeHotkeys{})
	got, err := a.SetCaptureHotkey("F9")
	mustNoErr(t, err)
	if got.Accelerator != "F9" {
		t.Fatalf("accelerator = %q, want F9", got.Accelerator)
	}
}

func TestCaptureHotkey_AKeyAnotherAppOwnsReportsAConflict(t *testing.T) {
	a, _ := hotkeyApp(t, &fakeHotkeys{refuse: errors.New("hotkey already registered")})
	got := a.GetCaptureHotkey()
	if got.State != app.CaptureHotkeyConflict || got.Accelerator != "Alt+F7" {
		t.Fatalf("status = %+v, want Alt+F7 in conflict", got)
	}
}

func TestCaptureHotkey_ServerModeReportsUnsupported(t *testing.T) {
	a, _ := hotkeyApp(t, &fakeHotkeys{unsupported: true})
	if got := a.GetCaptureHotkey(); got.State != app.CaptureHotkeyUnsupported {
		t.Fatalf("status = %+v, want unsupported", got)
	}
}
