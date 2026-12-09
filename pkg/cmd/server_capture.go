package cmd

import (
	"net/http"

	"recall/pkg/app"
)

// The capture aids: the "new match" marker, the checklist of the current
// match's screens, the global hotkey that presses the marker, and where the
// checklist shows (masthead or pop-out window). Every 4xx
// comes off the central ladder in problems.go.
func registerCaptureRoutes(apiMux *http.ServeMux, a *app.App) {
	apiMux.HandleFunc("POST /api/v1/match-markers", handleMarkNewMatch(a))
	apiMux.HandleFunc("GET /api/v1/capture-checklist", handleGetCaptureChecklist(a))

	apiMux.HandleFunc("GET /api/v1/settings/capture-hotkey", handleGetCaptureHotkey(a))
	apiMux.HandleFunc("PUT /api/v1/settings/capture-hotkey", handleSetCaptureHotkey(a))
	apiMux.HandleFunc("DELETE /api/v1/settings/capture-hotkey", handleResetCaptureHotkey(a))

	apiMux.HandleFunc("GET /api/v1/settings/capture-tracker", handleGetCaptureTracker(a))
	apiMux.HandleFunc("PUT /api/v1/settings/capture-tracker", handleSetCaptureTracker(a))
}

func handleMarkNewMatch(a *app.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		marker, err := a.MarkNewMatch()
		if writeError(w, r, err) {
			return
		}
		writeJSONStatus(w, r, http.StatusCreated, marker)
	}
}

func handleGetCaptureChecklist(a *app.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		checklist, err := a.GetCaptureChecklist()
		writeJSON(w, r, checklist, err)
	}
}

func handleGetCaptureHotkey(a *app.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, r, a.GetCaptureHotkey(), nil)
	}
}

// handleSetCaptureHotkey rebinds the hotkey. accelerator is required and
// may be empty, which turns the hotkey off — so it decodes through a pointer,
// where an omitted field and an empty one stay apart.
func handleSetCaptureHotkey(a *app.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Accelerator *string `json:"accelerator"`
		}
		if err := decodeJSONBody(r, &body); err != nil || body.Accelerator == nil {
			writeProblem(w, r, probInvalidBody, `body must be {"accelerator":"..."}`)
			return
		}
		status, err := a.SetCaptureHotkey(*body.Accelerator)
		writeJSON(w, r, status, err)
	}
}

func handleResetCaptureHotkey(a *app.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status, err := a.ResetCaptureHotkey()
		writeJSON(w, r, status, err)
	}
}

func handleGetCaptureTracker(a *app.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, r, a.GetCaptureTracker(), nil)
	}
}

func handleSetCaptureTracker(a *app.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Placement app.CaptureTrackerPlacement `json:"placement"`
		}
		if err := decodeJSONBody(r, &body); err != nil {
			writeProblem(w, r, probInvalidBody, `body must be {"placement":"masthead"|"window"}`)
			return
		}
		status, err := a.SetCaptureTracker(body.Placement)
		writeJSON(w, r, status, err)
	}
}
