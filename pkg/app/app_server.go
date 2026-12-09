//go:build serveronly

package app

import (
	"encoding/json"
	"errors"

	"recall/pkg/match"
)

// emitParseProgress broadcasts per-file progress to SSE subscribers.
// `a.SSEHub` is read once, atomically; `SSEHub.BroadcastData` itself
// is nil-safe, so the parse loop can fire without a TOCTOU check.
func (a *App) emitParseProgress(p ParseProgressEvent) {
	data, _ := json.Marshal(p)
	a.SSEHub.BroadcastData("parse-progress", string(data))
}

// emitWatchState announces what the watcher is doing now — read at send
// time, so two changes racing to announce still leave the last word true.
// Guaranteed delivery: nothing re-sends it.
func (a *App) emitWatchState() {
	data, _ := json.Marshal(WatchStateEvent{WatchState: a.GetWatchState()})
	a.SSEHub.BroadcastGuaranteed("watch-state", string(data))
}

// emitWatchActivity broadcasts the watcher's pending-file tally to SSE
// subscribers — the masthead's "watching · N new" dot.
func (a *App) emitWatchActivity(ev WatchActivityEvent) {
	data, _ := json.Marshal(ev)
	a.SSEHub.BroadcastData("watch-activity", string(data))
}

// emitMatchUpdated broadcasts a freshly-aggregated match.Record to SSE
// subscribers. Counterpart to the Wails build's variant — same wire
// shape, server-only emit path.
func (a *App) emitMatchUpdated(rec match.Record) {
	data, _ := json.Marshal(rec)
	a.SSEHub.BroadcastData("match-updated", string(data))
}

// emitTesseractStatus broadcasts the background-probe status to SSE
// subscribers (server mode has no Wails event bus). Guaranteed delivery:
// the probe reports once, and a dropped report leaves the engine banner up
// for the session.
func (a *App) emitTesseractStatus(s TesseractStatus) {
	data, _ := json.Marshal(s)
	a.SSEHub.BroadcastGuaranteed("tesseract-status", string(data))
}

// emitCoachSessionChanged broadcasts the coaching session's open/closed
// state to SSE subscribers — the server-mode twin of the Wails emit, so
// every connected tab flips its write gate together.
//
// It reads the session as it stands NOW rather than taking the caller's
// view: a close and an open racing past the session lock would otherwise
// announce in the wrong order, and the last word would be a lie. Guaranteed
// delivery, because nothing ever re-sends it.
func (a *App) emitCoachSessionChanged() {
	active := a.coachSessionActive()
	data, _ := json.Marshal(CoachSessionChangedEvent{Active: active})
	a.SSEHub.BroadcastGuaranteed("coach-session-changed", string(data))
}

// emitRunFinished broadcasts a run's end to SSE subscribers. Terminal
// event → BroadcastGuaranteed, so a slow consumer's full buffer can't drop it
// (the run would look like it never ended).
func (a *App) emitRunFinished(ev RunFinishedEvent) {
	data, _ := json.Marshal(ev)
	a.SSEHub.BroadcastGuaranteed("run-finished", string(data))
}

// SaveBackupToFile is not available in server mode (no native dialogs).
// The HTTP API exposes GET /api/v1/database which streams the same snapshot.
func (a *App) SaveBackupToFile() (string, error) {
	return "", errors.New("native dialogs unavailable in server mode; use GET /api/v1/database")
}

// SaveBundleToFile is not available in server mode (no native dialogs).
// The HTTP API exposes POST /api/v1/exports/bundle for the same payload.
func (a *App) SaveBundleToFile(_ []string, _, _ bool) (string, error) {
	return "", errors.New("native dialogs unavailable in server mode; use POST /api/v1/exports/bundle")
}

// SaveShareBundleToFile is not available in server mode (no native dialogs).
// The HTTP API exposes POST /api/v1/exports/bundle, whose optional `share`
// block produces the same identified payload.
func (a *App) SaveShareBundleToFile(_ []string, _, _ bool, _ SharePlayer) (string, error) {
	return "", errors.New("native dialogs unavailable in server mode; use POST /api/v1/exports/bundle with a share block")
}

// SaveDiagnosticBundleToFile is not available in server mode (no native
// dialogs). The HTTP API exposes POST /api/v1/exports/diagnostic for
// the same payload.
func (a *App) SaveDiagnosticBundleToFile(_ []ReportFile) (string, error) {
	return "", errors.New("native dialogs unavailable in server mode; use POST /api/v1/exports/diagnostic")
}

// SaveTextToFile is not available in server mode (no native dialogs). The
// browser builds the CSV Blob and triggers a download client-side, so no
// server round-trip is needed.
func (a *App) SaveTextToFile(_, _ string) (string, error) {
	return "", errors.New("native dialogs unavailable in server mode; the browser downloads the CSV client-side")
}

// SaveWebPageToFile is not available in server mode (no native dialogs).
// The browser builds the HTML Blob and triggers a download client-side, so
// no server round-trip is needed.
func (a *App) SaveWebPageToFile(_, _, _ string) (string, error) {
	return "", errors.New("native dialogs unavailable in server mode; the browser downloads the page client-side")
}

// LoadRestoreFromFile is not available in server mode (no native dialogs).
// The HTTP API exposes PUT /api/v1/database which accepts the same snapshot.
func (a *App) LoadRestoreFromFile() (string, error) {
	return "", errors.New("native dialogs unavailable in server mode; use PUT /api/v1/database")
}

// LoadMatchImportFromFile is not available in server mode (no native dialogs).
// The HTTP API exposes POST /api/v1/imports which accepts the same bundle.
func (a *App) LoadMatchImportFromFile() (MatchImportResult, error) {
	return MatchImportResult{}, errors.New("native dialogs unavailable in server mode; use POST /api/v1/imports")
}

// LoadCoachBundleFromFile is not available in server mode (no native
// dialogs). The HTTP API exposes POST /api/v1/coach/session, which takes
// the same bundle bytes.
func (a *App) LoadCoachBundleFromFile() (CoachSessionResult, error) {
	return CoachSessionResult{}, errors.New("native dialogs unavailable in server mode; use POST /api/v1/coach/session")
}

// SaveCoachNotesToFile is not available in server mode (no native
// dialogs). The HTTP API exposes POST /api/v1/coach/session/export, which
// streams the same archive.
func (a *App) SaveCoachNotesToFile() (string, error) {
	return "", errors.New("native dialogs unavailable in server mode; use POST /api/v1/coach/session/export")
}

// PickTesseractBinary is not available in server mode (no native dialogs).
// The HTTP API exposes PUT /api/v1/settings/tesseract for the same purpose.
func (a *App) PickTesseractBinary() (TesseractStatus, error) {
	return a.tessStatusSnapshot(), errors.New("native dialogs unavailable in server mode; use PUT /api/v1/settings/tesseract")
}

// PickScreenshotsDir is not available in server mode (no native dialogs).
// The HTTP API exposes PUT /api/v1/settings/screenshots-folder for the same purpose.
func (a *App) PickScreenshotsDir() (string, error) {
	return a.settingsSnapshot().ScreenshotsDir, errors.New("native dialogs unavailable in server mode; use PUT /api/v1/settings/screenshots-folder")
}

// emitMatchMarked announces a "new match" press to SSE subscribers.
func (a *App) emitMatchMarked(m MatchMarker) {
	data, _ := json.Marshal(m)
	a.SSEHub.BroadcastData("match-marked", string(data))
}

func (a *App) emitCaptureTrackerChanged(s CaptureTrackerStatus) {
	data, _ := json.Marshal(s)
	a.SSEHub.BroadcastData("capture-tracker-changed", string(data))
}

// platformHotkeys is the server build's: there is no desktop to listen on.
type platformHotkeys struct{}

var _ hotkeyBinder = platformHotkeys{}

func (platformHotkeys) Bind(string, func()) error { return ErrHotkeysUnsupported }

func (platformHotkeys) Unbind(string) {}

func (platformHotkeys) Bound(string) bool { return false }
