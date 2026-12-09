import { onBeforeUnmount, onMounted } from 'vue'

import { EventsOff, EventsOn } from '@/api-client'
import { playChime } from '@/composables/ingest/captureChime'
import { refreshCaptureChecklist } from '@/queries/capture'

const EVENTS = ['match-marked', 'run-finished'] as const

/**
 * The pop-out tracker's own event wiring. It is a separate small app, so it
 * listens for the two events that move the checklist: a "new match" press —
 * the in-game hotkey's above all, which no window made — and a parse's end.
 * The tone is the player's confirmation; while the checklist is popped out,
 * this window is the one that plays it.
 */
export function useTrackerEvents(): void {
  onMounted(() => {
    EventsOn('match-marked', () => {
      playChime('marked')
      void refreshCaptureChecklist()
    })
    EventsOn('run-finished', () => { void refreshCaptureChecklist() })
  })
  onBeforeUnmount(() => { for (const name of EVENTS) EventsOff(name) })
}
