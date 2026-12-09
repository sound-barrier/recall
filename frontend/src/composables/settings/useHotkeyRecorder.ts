import { computed, ref } from 'vue'

import type { CaptureHotkeyStatus } from '@/api-client'
import { hotkeyFromKeydown, type HotkeyPress } from '@/match/capture/hotkey'
import { resetCaptureHotkey, setCaptureHotkey, useCaptureHotkeyQuery } from '@/queries/capture'
import { serverErrorText } from '@/error-helpers'

const REFUSALS = {
  'needs-modifier': 'A letter or number needs Ctrl or Alt held with it.',
  unsupported: 'Use a letter, a number or F1–F24, with Ctrl, Alt or Shift.',
} as const

const STATE_TEXT: Record<CaptureHotkeyStatus['state'], string> = {
  active: 'Listening, even while the game has focus.',
  off: 'Off. The New match button in the header still works.',
  conflict: 'Another app already uses this combination. Pick a different one.',
  unsupported: 'Global hotkeys work in the desktop app only.',
}

/**
 * The new-match hotkey setting, and the "press the keys you want" recorder
 * that rebinds it. Recording reads one keydown at a time: held modifiers wait,
 * Escape cancels, and the first complete combination is saved.
 */
export function useHotkeyRecorder() {
  const query = useCaptureHotkeyQuery()
  const status = computed(() => query.data.value)
  const stateText = computed(() => (status.value ? STATE_TEXT[status.value.state] : ''))

  const recording = ref(false)
  const message = ref('')

  function start(): void {
    message.value = ''
    recording.value = true
  }

  function cancel(): void {
    recording.value = false
  }

  async function save(write: Promise<CaptureHotkeyStatus>): Promise<void> {
    try {
      await write
      message.value = ''
    } catch (e) {
      message.value = serverErrorText(e, 'Could not save the hotkey')
    }
  }

  async function onKeydown(e: HotkeyPress & { key: string; preventDefault: () => void }): Promise<void> {
    if (!recording.value) return
    e.preventDefault()
    if (e.key === 'Escape') {
      cancel()
      return
    }
    const reading = hotkeyFromKeydown(e)
    if (!reading.ok) {
      if (reading.reason !== 'incomplete') message.value = REFUSALS[reading.reason]
      return
    }
    recording.value = false
    await save(setCaptureHotkey(reading.accelerator))
  }

  return {
    status,
    stateText,
    recording,
    message,
    start,
    cancel,
    onKeydown,
    turnOff: () => save(setCaptureHotkey('')),
    reset: () => save(resetCaptureHotkey()),
  }
}
