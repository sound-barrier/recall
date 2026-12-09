import { useQuery } from '@tanstack/vue-query'

import {
  GetCaptureChecklist,
  GetCaptureHotkey,
  GetCaptureTracker,
  MarkNewMatch,
  ResetCaptureHotkey,
  SetCaptureHotkey,
  SetCaptureTracker,
  type CaptureHotkeyStatus,
  type CaptureTrackerPlacement,
  type CaptureTrackerStatus,
  type MatchMarker,
} from '@/api-client'
import { getQueryClient } from '@/queries/client'
import { qk } from '@/queries/keys'
import { writeSetting } from '@/queries/settings'

// The capture aids: the checklist of the current match's screens, the
// "new match" marker that resets it, and the hotkey that presses the marker
// from inside the game.

export function useCaptureChecklistQuery() {
  return useQuery({
    queryKey: qk.captureChecklist,
    queryFn: GetCaptureChecklist,
  }, getQueryClient())
}

/** A marker press or a parse's end moved the checklist — read it again. */
export function refreshCaptureChecklist(): Promise<void> {
  return getQueryClient().invalidateQueries({ queryKey: qk.captureChecklist })
}

export async function markNewMatch(): Promise<MatchMarker> {
  const marker = await MarkNewMatch()
  await refreshCaptureChecklist()
  return marker
}

export function useCaptureHotkeyQuery() {
  return useQuery({
    queryKey: qk.settings.captureHotkey,
    queryFn: GetCaptureHotkey,
    meta: { banner: 'Could not load the new-match hotkey' },
  }, getQueryClient())
}

async function saved(write: Promise<CaptureHotkeyStatus>): Promise<CaptureHotkeyStatus> {
  const status = await write
  writeSetting(qk.settings.captureHotkey, status)
  return status
}

/** "" turns the hotkey off. */
export function setCaptureHotkey(accelerator: string): Promise<CaptureHotkeyStatus> {
  return saved(SetCaptureHotkey(accelerator))
}

export function resetCaptureHotkey(): Promise<CaptureHotkeyStatus> {
  return saved(ResetCaptureHotkey())
}

export function useCaptureTrackerQuery() {
  return useQuery({
    queryKey: qk.settings.captureTracker,
    queryFn: GetCaptureTracker,
  }, getQueryClient())
}

/** The pop-out opened or closed — maybe by its own close button. */
export function applyCaptureTracker(status: CaptureTrackerStatus): void {
  writeSetting(qk.settings.captureTracker, status)
}

/** Whether the checklist lives in the pop-out now, by the cached setting. */
export function trackerPoppedOut(): boolean {
  return getQueryClient().getQueryData<CaptureTrackerStatus>(qk.settings.captureTracker)?.placement === 'window'
}

export async function setCaptureTracker(placement: CaptureTrackerPlacement): Promise<CaptureTrackerStatus> {
  const status = await SetCaptureTracker(placement)
  applyCaptureTracker(status)
  return status
}
