import { IS_WAILS, wailsCall } from '@/api-platform'
import { unwrap, unwrapVoid } from '@/api-unwrap'
import * as sdk from '@/client/sdk.gen'
import type { NamedCandidateStats } from '@/api/types'
import type {
  CaptureHotkeyStatus,
  CaptureTrackerPlacement,
  CaptureTrackerStatus,
  TesseractStatus,
  AutoBackupStatus,
  NamedCandidate,
  ProbeResult,
  WatcherStatus,
} from '@/client/types.gen'

// Re-exported wire types — consumers import these instead of reaching into
// the generated module directly.

// ─── Settings ──────────────────────────────────────────────────────────────

export function GetScreenshotsDir(): Promise<string> {
  return unwrap(sdk.getScreenshotsFolder()).then(d => d.path)
}

// Desktop: native folder picker (falls back to the existing value on
// cancel). Server mode: prompt for a path and PUT it.
export async function PickScreenshotsDir(): Promise<string> {
  if (IS_WAILS) return wailsCall('PickScreenshotsDir')
  const current = await GetScreenshotsDir()
  const p = window.prompt('Screenshots directory path:', current)
  if (!p) return current
  await SetScreenshotsDir(p)
  return p
}

// GetScreenshotsFolderCandidates returns the per-source picker list
// (empty on non-Windows — auto-detect is Windows-only by design).
export function GetScreenshotsFolderCandidates(): Promise<NamedCandidate[]> {
  return unwrap(sdk.getScreenshotsFolderCandidates())
}

// The deferred per-source diagnostics call. The picker grid fetches this
// after the cards mount so the directory walk (bounded to 1000 entries
// per source) doesn't block the visible UI.
export function GetScreenshotsFolderCandidateStats(): Promise<NamedCandidateStats[]> {
  return unwrap(sdk.getScreenshotsFolderCandidateStats())
}

// SetScreenshotsDir persists `path` as the active screenshots directory.
// Used by the "Detect Overwatch Folder" button to apply a probe result
// without going through the native folder picker.
export function SetScreenshotsDir(path: string): Promise<void> {
  return unwrapVoid(sdk.setScreenshotsFolder({ body: { path } }))
}

// ResetScreenshotsDir clears the persisted screenshots folder and tears
// down the watcher. Symmetric with ResetTesseractPath.
export function ResetScreenshotsDir(): Promise<void> {
  return unwrapVoid(sdk.resetScreenshotsFolder())
}

// RevealScreenshotsDir opens the configured folder in the host OS file
// manager. No path argument: the configured folder is the only thing this
// action reveals, so passing an arbitrary path would widen attack surface.
export function RevealScreenshotsDir(): Promise<void> {
  return unwrapVoid(sdk.revealScreenshotsFolder())
}

// The Watch setting AND what the watcher is doing about it, in one read:
// Watch on over a deleted folder is `unavailable`. The `watch-state` event
// pushes every change of the second after this first read.
export function GetWatcherStatus(): Promise<WatcherStatus> {
  return unwrap(sdk.getWatchEnabled())
}

export function SetWatchEnabled(enabled: boolean): Promise<void> {
  return unwrapVoid(sdk.setWatchEnabled({ body: { enabled } }))
}

// ResetWindowSize forgets the remembered desktop window geometry and returns
// the live window to the default size for its display. No arguments: the
// default is computed Go-side from the monitor the window is actually on,
// which the frontend has no way to know.
export function ResetWindowSize(): Promise<void> {
  return unwrapVoid(sdk.resetWindowSize())
}

export function GetExitOnClose(): Promise<boolean> {
  return unwrap(sdk.getExitOnClose()).then(d => d.exit_on_close)
}

export function SetExitOnClose(exitOnClose: boolean): Promise<void> {
  return unwrapVoid(sdk.setExitOnClose({ body: { exit_on_close: exitOnClose } }))
}

export function GetTesseractStatus(): Promise<TesseractStatus> {
  return unwrap(sdk.getTesseractSettings())
}

// Desktop: native file picker. Server mode: prompt for the binary path
// then PUT it, echoing the re-detected status.
export async function PickTesseractBinary(): Promise<TesseractStatus> {
  if (IS_WAILS) return wailsCall('PickTesseractBinary')
  const current = await GetTesseractStatus().then(d => d.path || '')
  const p = window.prompt('Path to Tesseract binary:', current)
  if (!p) return GetTesseractStatus()
  return SetTesseractPath(p)
}

// Reset to the platform default — modeled server-side as DELETE on the
// tesseract setting (the user-set override is the thing being deleted).
// Returns the re-detected status.
export function ResetTesseractPath(): Promise<TesseractStatus> {
  return unwrap(sdk.resetTesseractPath())
}

// ProbeTesseractBinary walks per-OS install locations + PATH and returns
// the first that resolves to a working Tesseract 5.x. Read-only — the
// caller (Detect button) decides whether to apply via SetTesseractPath.
export function ProbeTesseractBinary(): Promise<ProbeResult> {
  return unwrap(sdk.probeTesseractBinary())
}

// SetTesseractPath applies a known path (from the picker or the Detect
// probe) and returns the re-detected status.
export function SetTesseractPath(path: string): Promise<TesseractStatus> {
  return unwrap(sdk.setTesseractPath({ body: { path } }))
}

export function GetAutoBackupStatus(): Promise<AutoBackupStatus> {
  return unwrap(sdk.getAutoBackupStatus())
}

export function SetAutoBackupInterval(intervalDays: number): Promise<AutoBackupStatus> {
  return unwrap(sdk.setAutoBackupInterval({ body: { interval_days: intervalDays } }))
}

// The global "new match" hotkey. `state` is what it is doing, not what the
// setting asks: a combination another app owns saves but reads `conflict`.
export function GetCaptureHotkey(): Promise<CaptureHotkeyStatus> {
  return unwrap(sdk.getCaptureHotkey())
}

// "" turns the hotkey off. The accelerator must be in HotkeyAccelerator's one
// spelling — formatHotkey (@/match/capture/hotkey) builds it from a key press.
export function SetCaptureHotkey(accelerator: string): Promise<CaptureHotkeyStatus> {
  return unwrap(sdk.setCaptureHotkey({ body: { accelerator } }))
}

export function ResetCaptureHotkey(): Promise<CaptureHotkeyStatus> {
  return unwrap(sdk.resetCaptureHotkey())
}

// Where the current-match checklist shows: the masthead strip, or the
// always-on-top pop-out window (desktop only — window_supported says which).
export function GetCaptureTracker(): Promise<CaptureTrackerStatus> {
  return unwrap(sdk.getCaptureTracker())
}

export function SetCaptureTracker(placement: CaptureTrackerPlacement): Promise<CaptureTrackerStatus> {
  return unwrap(sdk.setCaptureTracker({ body: { placement } }))
}
