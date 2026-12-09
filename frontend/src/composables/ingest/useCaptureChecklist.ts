import { computed, ref, watch } from 'vue'

import type { CaptureChecklist, CaptureScreens } from '@/api-client'
import { playChime } from '@/composables/ingest/captureChime'
import { markNewMatch, useCaptureChecklistQuery, useCaptureHotkeyQuery } from '@/queries/capture'
import { serverErrorText } from '@/error-helpers'
import { useAppStore } from '@/stores/app'

export interface CaptureChip {
  label: string
  // How many of this screen the match has: one PERSONAL per hero played.
  count: number
  // RANK only exists for a competitive match, so its absence is not a gap.
  optional: boolean
  // What a screen reader hears after the label.
  status: string
}

function chip(label: string, count: number, optional = false): CaptureChip {
  const missing = optional ? 'not captured, competitive only' : 'not captured'
  return { label, count, optional, status: count > 0 ? 'captured' : missing }
}

function screensCaptured(s: CaptureScreens | undefined): number {
  if (!s) return 0
  return Number(s.summary) + Number(s.teams) + s.personal + Number(s.rank)
}

/**
 * The match being captured now, as chips, plus the "new match" press. A tone
 * plays when a parse adds a screen to the same match — the player is in the
 * game, and the tone is what tells them the shot landed.
 */
export function useCaptureChecklist() {
  const query = useCaptureChecklistQuery()
  const checklist = computed<CaptureChecklist | undefined>(() => query.data.value)

  const chips = computed<CaptureChip[]>(() => {
    const s = checklist.value?.screens
    return [
      chip('Summary', Number(s?.summary ?? false)),
      chip('Teams', Number(s?.teams ?? false)),
      chip('Personal', s?.personal ?? 0),
      chip('Rank', Number(s?.rank ?? false), true),
    ]
  })

  watch(checklist, (next, prev) => {
    if (!next?.match_key || next.match_key !== prev?.match_key) return
    if (screensCaptured(next.screens) > screensCaptured(prev.screens)) playChime('captured')
  })

  const marking = ref(false)
  async function mark(): Promise<void> {
    if (marking.value) return
    marking.value = true
    try {
      await markNewMatch()
    } catch (e) {
      useAppStore().setError(serverErrorText(e, 'Could not mark a new match'))
    } finally {
      marking.value = false
    }
  }

  // A new match is marked and nothing of it has been parsed yet.
  const waiting = computed(() => !!checklist.value?.marked_at && !checklist.value.match_key)

  return { checklist, chips, waiting, marking, mark }
}

/**
 * The in-game hotkey as a hint beside "New match", and the button's title.
 * Empty while the hotkey is off or not listening: a hint for a key that does
 * nothing would send the player looking for a problem in the wrong place.
 */
export function useNewMatchHint() {
  const hotkey = useCaptureHotkeyQuery()
  const hint = computed(() => {
    const status = hotkey.data.value
    return status?.state === 'active' ? status.accelerator : ''
  })
  const title = computed(() => {
    const base = 'Start a new match: screenshots from now on never join the last one'
    return hint.value ? `${base} (${hint.value} in game)` : base
  })
  return { hint, title }
}
