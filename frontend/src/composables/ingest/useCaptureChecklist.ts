import { computed, ref, watch } from 'vue'

import type { CaptureChecklist, CaptureScreens } from '@/api-client'
import { playChime } from '@/composables/ingest/captureChime'
import { markNewMatch, useCaptureChecklistQuery } from '@/queries/capture'
import { serverErrorText } from '@/error-helpers'
import { useAppStore } from '@/stores/app'

export interface CaptureChip {
  label: string
  // How many of this screen the match has: one PERSONAL per hero played.
  count: number
  // RANK only exists for a competitive match, so its absence is not a gap.
  optional: boolean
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
      { label: 'Summary', count: Number(s?.summary ?? false), optional: false },
      { label: 'Teams', count: Number(s?.teams ?? false), optional: false },
      { label: 'Personal', count: s?.personal ?? 0, optional: false },
      { label: 'Rank', count: Number(s?.rank ?? false), optional: true },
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

  return { checklist, chips, marking, mark }
}
