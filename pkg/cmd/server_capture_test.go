package cmd_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"recall/pkg/db"
	"recall/pkg/db/dbtest"
)

const (
	matchMarkersPath     = "/api/v1/match-markers"
	captureChecklistPath = "/api/v1/capture-checklist"
	captureHotkeyPath    = "/api/v1/settings/capture-hotkey"
)

func newCaptureMux(t *testing.T) (*dbtest.Fake, *http.ServeMux) {
	t.Helper()
	t.Setenv("RECALL_DATA_DIR", t.TempDir())
	fs := dbtest.New()
	_, mux := newTestApp(t, fs)
	return fs, mux
}

func decodeInto(t *testing.T, body []byte, v any) {
	t.Helper()
	if err := json.Unmarshal(body, v); err != nil {
		t.Fatalf("decode %q: %v", body, err)
	}
}

func TestMatchMarkers_PostCreatesAMarkerTheChecklistReports(t *testing.T) {
	fs, mux := newCaptureMux(t)
	fs.Summaries = []db.SummaryRow{{Filename: "Overwatch 2 Screenshot 2026.07.01 - 14.00.00.00.png", MatchKey: "match-a"}}

	rec := fire(t, mux, http.MethodPost, matchMarkersPath, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, want 201; body=%q", rec.Code, rec.Body.String())
	}
	var marker struct {
		MarkedAt string `json:"marked_at"`
	}
	decodeInto(t, rec.Body.Bytes(), &marker)
	if marker.MarkedAt == "" {
		t.Fatal("marked_at is empty")
	}

	rec = get(t, mux, captureChecklistPath)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET checklist status = %d; body=%q", rec.Code, rec.Body.String())
	}
	var checklist struct {
		MarkedAt string         `json:"marked_at"`
		MatchKey *string        `json:"match_key"`
		Screens  map[string]any `json:"screens"`
	}
	decodeInto(t, rec.Body.Bytes(), &checklist)
	if checklist.MarkedAt != marker.MarkedAt || checklist.MatchKey != nil {
		t.Fatalf("checklist = %+v, want the new marker and no match yet", checklist)
	}
	if checklist.Screens["personal"] != float64(0) || checklist.Screens["summary"] != false {
		t.Fatalf("screens = %v, want an empty set", checklist.Screens)
	}
}

type hotkeyStatus struct {
	Accelerator string `json:"accelerator"`
	Default     string `json:"default"`
	State       string `json:"state"`
}

func TestCaptureHotkey_GetPutDeleteRoundTrip(t *testing.T) {
	_, mux := newCaptureMux(t)
	var status hotkeyStatus
	decodeInto(t, get(t, mux, captureHotkeyPath).Body.Bytes(), &status)
	// No desktop under test: the setting is still readable and writable.
	if status != (hotkeyStatus{Accelerator: "Alt+F7", Default: "Alt+F7", State: "unsupported"}) {
		t.Fatalf("initial status = %+v", status)
	}

	rec := put(t, mux, captureHotkeyPath, map[string]string{"accelerator": "Ctrl+Shift+F8"})
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d; body=%q", rec.Code, rec.Body.String())
	}
	decodeInto(t, rec.Body.Bytes(), &status)
	if status.Accelerator != "Ctrl+Shift+F8" {
		t.Fatalf("PUT echoed %+v", status)
	}

	rec = put(t, mux, captureHotkeyPath, map[string]string{"accelerator": ""})
	decodeInto(t, rec.Body.Bytes(), &status)
	if rec.Code != http.StatusOK || status.State != "off" {
		t.Fatalf("PUT off = %d %+v", rec.Code, status)
	}

	rec = del(t, mux, captureHotkeyPath)
	decodeInto(t, rec.Body.Bytes(), &status)
	if rec.Code != http.StatusOK || status.Accelerator != "Alt+F7" {
		t.Fatalf("DELETE = %d %+v, want the default back", rec.Code, status)
	}
}

func TestCaptureHotkey_PutRefusesAnInvalidAccelerator(t *testing.T) {
	_, mux := newCaptureMux(t)
	for _, body := range []string{`{"accelerator":"Q"}`, `{"accelerator":7}`, `{}`, `{"accelerator":null}`} {
		rec := putRaw(t, mux, captureHotkeyPath, body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("PUT %s status = %d, want 400; body=%q", body, rec.Code, rec.Body.String())
		}
	}
}

const captureTrackerPath = "/api/v1/settings/capture-tracker"

func TestCaptureTracker_ServerModeShowsTheMastheadAndCannotPopOut(t *testing.T) {
	_, mux := newCaptureMux(t)
	rec := get(t, mux, captureTrackerPath)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d; body=%q", rec.Code, rec.Body.String())
	}
	var status struct {
		Placement       string `json:"placement"`
		WindowSupported bool   `json:"window_supported"`
	}
	decodeInto(t, rec.Body.Bytes(), &status)
	if status.Placement != "masthead" || status.WindowSupported {
		t.Fatalf("status = %+v, want masthead with no pop-out", status)
	}

	rec = fire(t, mux, http.MethodPut, captureTrackerPath, map[string]string{"placement": "window"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("PUT window status = %d, want 409; body=%q", rec.Code, rec.Body.String())
	}
	rec = fire(t, mux, http.MethodPut, captureTrackerPath, map[string]string{"placement": "masthead"})
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT masthead status = %d, want 200; body=%q", rec.Code, rec.Body.String())
	}
}

func TestCaptureTracker_RejectsAnUnknownPlacement(t *testing.T) {
	_, mux := newCaptureMux(t)
	for _, body := range []any{map[string]string{"placement": "sidebar"}, map[string]string{}} {
		rec := fire(t, mux, http.MethodPut, captureTrackerPath, body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("PUT %v status = %d, want 400", body, rec.Code)
		}
	}
}
