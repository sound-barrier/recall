//go:build !serveronly

package cmd

import (
	"embed"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"recall/pkg/app"
	"recall/pkg/applog"
)

// External targets for the Help menu (the browser/kebab equivalents live in
// frontend/src/app-links.ts — keep the two in lockstep).
const (
	docsURL   = "https://sound-barrier.github.io/recall/"
	issuesURL = "https://github.com/sound-barrier/recall/issues"
)

// RunWails launches the full Wails v3 native-window desktop application. The
// App is registered as a v3 service (its exported methods become the frontend
// bindings + its ServiceStartup runs the cold-boot init); the screenshots
// handler rides the AssetServer middleware chain; the window auto-sizes to a
// share of the display on first paint.
func RunWails(a *app.App, assets embed.FS) {
	// The desktop's ServiceStartup hands Startup a real lifecycle context, so the
	// background engine probe's "tesseract-status" emit is safe here.
	app.EnableTesseractProbeOnStartup()
	app.EnableAutoBackupOnStartup()
	app.EnableSnapshotBeforeMigrating()

	// Declared up front so the single-instance callback can focus it — the
	// window itself is created after application.New below.
	var win *application.WebviewWindow

	// Native desktop notifications (parse-complete). Registered as a v3 service
	// for lifecycle management; the parse-complete sender is wired below.
	notifier := notifications.New()

	// The window sizer is built first because the window options below are its
	// output: what was saved last session can only reach InitialPosition
	// through the options literal. Reading the file needs nothing but the
	// install dir, so it is safe this early.
	sizer := newWindowSizer(geometryPath())

	wailsApp := application.New(application.Options{
		Name:        "Recall",
		Description: "Overwatch screenshot telemetry — local match history + trends",
		Services: []application.Service{
			application.NewService(a),
			application.NewService(notifier),
			// Placed last on purpose: services start in registration order,
			// and the sizer's startup hook is the one moment where the screen
			// list is known and the window has not been created yet.
			application.NewService(sizer),
		},
		Assets: application.AssetOptions{
			// Embedded frontend/dist, with the /_screenshot/ handler and the
			// REST API short-circuited ahead of it. The API middleware serves
			// the same mux RunServer exposes, so the frontend talks plain
			// HTTP in both desktop and server modes. Handler stays the FS
			// server — it is the Vite dev-proxy in non-production builds.
			Handler: application.AssetFileServerFS(assets),
			Middleware: application.ChainMiddleware(
				screenshotsMiddleware(a.ScreenshotHandler()),
				momentImagesMiddleware(a.MomentImageHandler()),
				apiMiddleware(desktopAPIHandler(a)),
			),
		},
		Mac: application.MacOptions{
			// false so closing the window keeps Recall alive in the menu-bar tray
			// (the background-watcher) instead of quitting; the tray's "Quit
			// Recall" + Cmd+Q are the explicit exits.
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		// A second `recall` launch focuses the running window instead of spawning
		// a rival process that would double-watch the folder and contend on the
		// SQLite file. UniqueID matches build/config.yml's productIdentifier.
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.sound-barrier.recall",
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if win != nil {
					win.Restore()
					win.Focus()
				}
			},
		},
	})

	// Native menu, per-OS (see desktopMenu): macOS gets the full Chrome/Firefox-
	// style menu bar wired to the in-app dialogs; Windows/Linux use the ⋮ kebab.
	if m := desktopMenu(runtime.GOOS); m != nil {
		wailsApp.Menu.Set(m)
	}

	win = wailsApp.Window.NewWithOptions(sizer.WindowOptions(application.WebviewWindowOptions{
		Title:            "Recall",
		BackgroundColour: application.NewRGB(27, 38, 54),
		URL:              "/",
	}))
	// Attach must come before setupSystemTray: both register a WindowClosing
	// hook, hooks run in registration order, and the systray's cancels the
	// event. Saving the geometry has to happen while the window still has one.
	sizer.Attach(wailsApp, win)
	a.WindowSize = sizer
	a.TrackerWindow = newTrackerWindow(wailsApp, a.TrackerWindowClosed)
	setupSystemTray(wailsApp, win, a)

	// In-app binary self-updater (Windows only). Returns nil — leaving
	// a.SelfUpdate unset and CanSelfUpdate false — on dev builds, non-Windows
	// builds, and unwritable installs, so the About dialog falls back to the
	// "Open release page" link there. Never reached in server mode
	// (RunServer is a different entry point; this file is !serveronly).
	a.SelfUpdate = initSelfUpdater(wailsApp, a)

	wireParseNotifications(notifier)

	if err := wailsApp.Run(); err != nil {
		applog.Subsystem("desktop").Error("wails run failed", "err", err)
	}
}

// wireParseNotifications wires native parse-complete notifications — but
// only when notifications can initialize without aborting (see
// notificationsSupported). Authorization is requested once on a goroutine
// (the macOS prompt needs the run loop RunWails starts right after);
// SendNotification degrades gracefully until/unless granted.
func wireParseNotifications(notifier *notifications.NotificationService) {
	if !notificationsSupported() {
		return
	}
	go func() { _, _ = notifier.RequestNotificationAuthorization() }()
	app.SetParseCompleteNotifier(func(matchCount int) {
		_ = notifier.SendNotification(notifications.NotificationOptions{
			ID:    "recall-parse-complete",
			Title: "Recall",
			Body:  parseCompleteBody(matchCount),
		})
	})
}

// parseCompleteBody renders the parse-complete notification body, pluralizing
// "match" on the distinct-match count.
func parseCompleteBody(matchCount int) string {
	if matchCount == 1 {
		return "Parsed 1 new match"
	}
	return fmt.Sprintf("Parsed %d new matches", matchCount)
}

// notificationsSupported reports whether native notifications can be wired
// without aborting the process. macOS's UNUserNotificationCenter throws an
// uncatchable Obj-C exception when the app has no bundle identifier — i.e. the
// raw binary run outside a .app (e.g. `./bin/Recall` straight from a build).
// Inside a .app bundle (every normal launch) it's fine; other OSes don't care.
func notificationsSupported() bool {
	if runtime.GOOS != "darwin" {
		return true
	}
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	return strings.Contains(exe, ".app/Contents/MacOS/")
}

// desktopMenu returns the native macOS menu bar (Chrome/Firefox style); nil off
// macOS, where the in-app ⋮ kebab handles it. Custom items emit `menu:*` events
// that the frontend's useNativeMenu opens the matching dialog for; Edit + Window
// stay native roles. Callbacks reach the running app via application.Get() so
// the builder needs no app handle (and stays nil-safe under test).
func desktopMenu(goos string) *application.Menu {
	if goos != "darwin" {
		return nil
	}

	emit := func(name string, data ...any) func(*application.Context) {
		return func(*application.Context) {
			if a := application.Get(); a != nil {
				a.Event.Emit(name, data...)
			}
		}
	}
	openURL := func(url string) func(*application.Context) {
		return func(*application.Context) {
			if a := application.Get(); a != nil {
				_ = a.Browser.OpenURL(url)
			}
		}
	}

	menu := application.NewMenu()

	recall := menu.AddSubmenu("Recall")
	recall.Add("About Recall").OnClick(emit("menu:about"))
	recall.AddSeparator()
	recall.Add("Settings…").SetAccelerator("CmdOrCtrl+,").OnClick(emit("menu:settings"))
	recall.AddSeparator()
	recall.Add("Hide Recall").SetAccelerator("CmdOrCtrl+H").OnClick(func(*application.Context) {
		if a := application.Get(); a != nil {
			a.Hide()
		}
	})
	recall.Add("Quit Recall").SetAccelerator("CmdOrCtrl+Q").OnClick(func(*application.Context) {
		if a := application.Get(); a != nil {
			a.Quit()
		}
	})

	menu.AddRole(application.EditMenu)

	view := menu.AddSubmenu("View")
	view.Add("Settings").SetAccelerator("CmdOrCtrl+1").OnClick(emit("menu:view", "settings"))
	view.Add("Parse").SetAccelerator("CmdOrCtrl+2").OnClick(emit("menu:view", "ingest"))
	view.Add("Matches").SetAccelerator("CmdOrCtrl+3").OnClick(emit("menu:view", "matches"))
	view.Add("Unknown").SetAccelerator("CmdOrCtrl+4").OnClick(emit("menu:view", "unknown"))

	menu.AddRole(application.WindowMenu)

	help := menu.AddSubmenu("Help")
	help.Add("Keyboard Shortcuts").OnClick(emit("menu:shortcuts"))
	help.Add("Recall Documentation").OnClick(openURL(docsURL))
	help.Add("Report an Issue").OnClick(openURL(issuesURL))
	help.AddSeparator()
	help.Add("About Recall").OnClick(emit("menu:about"))

	return menu
}

// apiMiddleware short-circuits `/api/v1/...` requests to the REST API
// handler before the AssetServer's downstream pipeline (Vite proxy in dev,
// embedded assets in production), mirroring screenshotsMiddleware. This is
// what lets the frontend use one fetch-based client in both desktop and
// server modes instead of the old Call.ByName RPC branch.
//
// Extracted for testability — see api_middleware_test.go.
func apiMiddleware(api http.Handler) application.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/v1/") {
				api.ServeHTTP(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// desktopAPIHandler wraps the shared API mux in the same middlewares
// RunServer applies, so desktop HTTP behavior (request IDs, body-size
// caps, nosniff) matches server mode exactly. The SSE route is absent by
// construction — see newAPIMux.
func desktopAPIHandler(a *app.App) http.Handler {
	return withRequestID(withSecurityHardening(withStartupGuard(a, newAPIMux(a))))
}

// probNotStarted: startup failed and the app is running only to explain why.
// 503 because the request is fine and the endpoint exists — there is simply
// no database behind it. Declared here rather than beside its siblings in
// problems.go because it is desktop-only: server mode exits on a failed
// startup, and under the serveronly tag this file does not build.
var probNotStarted = problemType{"not-started", "Service Unavailable", http.StatusServiceUnavailable}

// withStartupGuard answers every API call with the reason startup failed,
// instead of letting it reach a handler that dereferences a store which was
// never opened.
//
// Desktop is the only mode that needs this. RunServer checks StartupError and
// exits with the message; the asset server keeps serving BY DESIGN, so the
// window can come up and show the user what went wrong. That design put the
// app one fetch away from a nil dereference: the frontend boots, asks for
// /matches like always, and the process dies on a segfault — handing the user
// a stack trace instead of the message the app captured precisely so they
// would not get one.
//
// The startup-error endpoint itself is exempt. It is what the modal reads,
// and refusing it would leave a blank window explaining nothing.
func withStartupGuard(a *app.App, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := a.StartupError(); err != nil && r.URL.Path != startupErrorPath {
			writeProblem(w, r, probNotStarted, err.Error())
			return
		}
		next.ServeHTTP(w, r)
	})
}

// screenshotsMiddleware short-circuits `/_screenshot/...` requests to the
// provided handler before they hit the AssetServer's downstream pipeline (Vite
// proxy in dev, embedded assets in production). Wired as AssetOptions.Middleware
// so it runs ahead of Wails's internal asset handling in both dev and prod.
//
// Extracted for testability — see middleware_test.go.
func screenshotsMiddleware(screenshots http.Handler) application.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/_screenshot/") {
				screenshots.ServeHTTP(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// momentImagesMiddleware does for attachments what screenshotsMiddleware does
// for the watched folder: short-circuits their URL space ahead of the asset
// pipeline, in dev and production alike. Separate rather than folded into the
// one above because the two serve different things — a file the user owns
// versus bytes this app stored — and a middleware that answered for both would
// hide which one a request reached.
func momentImagesMiddleware(images http.Handler) application.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, app.MomentImagePrefix()) {
				images.ServeHTTP(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
