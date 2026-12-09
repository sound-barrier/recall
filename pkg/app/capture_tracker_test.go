package app_test

import (
	"errors"
	"testing"

	"recall/pkg/app"
	"recall/pkg/db/dbtest"
)

type fakeTrackerWindow struct {
	open   bool
	shows  int
	closes int
}

func (w *fakeTrackerWindow) Show() { w.open = true; w.shows++ }

func (w *fakeTrackerWindow) Close() { w.open = false; w.closes++ }

func trackerApp(t *testing.T, window app.TrackerPopOut) *app.App {
	t.Helper()
	isolateInstall(t)
	a := app.NewWithStore(dbtest.New())
	a.TrackerWindow = window
	return a
}

func TestCaptureTracker_DefaultsToTheMasthead(t *testing.T) {
	a := trackerApp(t, &fakeTrackerWindow{})
	got := a.GetCaptureTracker()
	want := app.CaptureTrackerStatus{Placement: app.CaptureTrackerMasthead, WindowSupported: true}
	if got != want {
		t.Fatalf("status = %+v, want %+v", got, want)
	}
}

func TestCaptureTracker_PoppingOutOpensTheWindowAndPersists(t *testing.T) {
	window := &fakeTrackerWindow{}
	a := trackerApp(t, window)
	got, err := a.SetCaptureTracker(app.CaptureTrackerWindow)
	mustNoErr(t, err)
	if got.Placement != app.CaptureTrackerWindow || !window.open {
		t.Fatalf("status = %+v, window open = %v; want the window placement, open", got, window.open)
	}
	if saved := app.LoadSettings(a).CaptureTracker; saved != app.CaptureTrackerWindow {
		t.Fatalf("persisted capture_tracker = %q, want window", saved)
	}
}

func TestCaptureTracker_BackToTheMastheadClosesTheWindow(t *testing.T) {
	window := &fakeTrackerWindow{}
	a := trackerApp(t, window)
	_, err := a.SetCaptureTracker(app.CaptureTrackerWindow)
	mustNoErr(t, err)
	got, err := a.SetCaptureTracker(app.CaptureTrackerMasthead)
	mustNoErr(t, err)
	if got.Placement != app.CaptureTrackerMasthead || window.open {
		t.Fatalf("status = %+v, window open = %v; want the masthead, window closed", got, window.open)
	}
}

func TestCaptureTracker_ClosingTheWindowReturnsTheChecklistToTheMasthead(t *testing.T) {
	window := &fakeTrackerWindow{}
	a := trackerApp(t, window)
	_, err := a.SetCaptureTracker(app.CaptureTrackerWindow)
	mustNoErr(t, err)
	window.open = false
	a.TrackerWindowClosed()
	if got := a.GetCaptureTracker().Placement; got != app.CaptureTrackerMasthead {
		t.Fatalf("placement after the user closed the window = %q, want masthead", got)
	}
	if saved := app.LoadSettings(a).CaptureTracker; saved != app.CaptureTrackerMasthead {
		t.Fatalf("persisted capture_tracker = %q, want masthead", saved)
	}
}

func TestCaptureTracker_RejectsAnUnknownPlacement(t *testing.T) {
	a := trackerApp(t, &fakeTrackerWindow{})
	if _, err := a.SetCaptureTracker("sidebar"); !errors.Is(err, app.ErrInvalidTrackerPlacement) {
		t.Fatalf("err = %v, want ErrInvalidTrackerPlacement", err)
	}
}

func TestCaptureTracker_WithoutADesktopThereIsNoWindowToPopOut(t *testing.T) {
	a := trackerApp(t, nil)
	if got := a.GetCaptureTracker(); got.WindowSupported {
		t.Fatalf("status = %+v, want window_supported false", got)
	}
	if _, err := a.SetCaptureTracker(app.CaptureTrackerWindow); !errors.Is(err, app.ErrTrackerWindowUnsupported) {
		t.Fatalf("err = %v, want ErrTrackerWindowUnsupported", err)
	}
}
