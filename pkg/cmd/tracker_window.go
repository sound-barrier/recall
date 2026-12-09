//go:build !serveronly

package cmd

import (
	"path/filepath"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"recall/pkg/app"
	"recall/pkg/applog"
	"recall/pkg/windowgeom"
)

const (
	trackerWidth  = 320
	trackerHeight = 260
)

// trackerWindow is the pop-out capture tracker: a small, always-on-top,
// ordinary desktop window a player parks on a second screen. It is not an
// overlay drawn into the game, which keeps it clear of anti-cheat.
//
// The window is created on Show and destroyed on Close rather than hidden, so
// a player who never pops it out never pays for a second webview.
type trackerWindow struct {
	wailsApp *application.App
	path     string
	// closedByUser hands the user's close button back to the shell, which
	// returns the checklist to the masthead.
	closedByUser func()

	mu       sync.Mutex
	win      *application.WebviewWindow
	quitting bool
}

var _ app.TrackerPopOut = (*trackerWindow)(nil)

// newTrackerWindow wires the pop-out. Quitting closes every window, and that
// close must not read as the user dismissing the tracker: the placement has
// to survive to the next launch.
func newTrackerWindow(wailsApp *application.App, closedByUser func()) *trackerWindow {
	t := &trackerWindow{
		wailsApp:     wailsApp,
		path:         filepath.Join(app.BaseDir(), "tracker-window.json"),
		closedByUser: closedByUser,
	}
	wailsApp.OnShutdown(func() {
		t.mu.Lock()
		t.quitting = true
		t.mu.Unlock()
	})
	return t
}

// Show opens the tracker, or brings an open one forward.
func (t *trackerWindow) Show() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.win != nil {
		t.win.Show()
		t.win.Focus()
		return
	}
	t.win = t.wailsApp.Window.NewWithOptions(t.options())
	win := t.win
	win.RegisterHook(events.Common.WindowClosing, func(*application.WindowEvent) { t.onClosing(win) })
}

// Close closes the tracker if it is open. The closing hook sees win already
// cleared, which is how it tells this apart from the user's close button.
func (t *trackerWindow) Close() {
	t.mu.Lock()
	win := t.win
	t.win = nil
	t.mu.Unlock()
	if win != nil {
		win.Close()
	}
}

func (t *trackerWindow) options() application.WebviewWindowOptions {
	opts := application.WebviewWindowOptions{
		Name:             "capture-tracker",
		Title:            "Recall · Match tracker",
		URL:              "/?tracker",
		Width:            trackerWidth,
		Height:           trackerHeight,
		MinWidth:         240,
		MinHeight:        160,
		AlwaysOnTop:      true,
		BackgroundColour: application.NewRGB(27, 38, 54),
	}
	if rect, ok := windowgeom.PlanFloating(windowgeom.Load(t.path), t.displays()); ok {
		opts.InitialPosition = application.WindowXY
		opts.X, opts.Y, opts.Width, opts.Height = rect.X, rect.Y, rect.Width, rect.Height
	}
	return opts
}

func (t *trackerWindow) onClosing(win *application.WebviewWindow) {
	t.saveGeometry(win)
	t.mu.Lock()
	byUser := t.win == win && !t.quitting
	if t.win == win {
		t.win = nil
	}
	t.mu.Unlock()
	if byUser {
		// Off the window's own event loop: the handler saves settings and
		// broadcasts, and none of that belongs on the UI thread.
		go t.closedByUser()
	}
}

func (t *trackerWindow) saveGeometry(win *application.WebviewWindow) {
	if win.IsMinimised() {
		return
	}
	b := win.Bounds()
	g := windowgeom.Geometry{X: b.X, Y: b.Y, Width: b.Width, Height: b.Height, Fingerprint: windowgeom.Fingerprint(t.displays())}
	if err := windowgeom.Save(t.path, g); err != nil {
		applog.Subsystem("tracker").Warn("could not save the tracker window position", "err", err)
	}
}

func (t *trackerWindow) displays() []windowgeom.Display {
	return displaysOf(t.wailsApp)
}
