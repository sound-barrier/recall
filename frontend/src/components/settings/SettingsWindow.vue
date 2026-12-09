<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { storeToRefs } from 'pinia'
import { useSettingsStore } from '@/stores/settings'
import { useHotkeyRecorder } from '@/composables/settings/useHotkeyRecorder'
import { setCaptureTracker, useCaptureTrackerQuery } from '@/queries/capture'
import type { CaptureTrackerPlacement } from '@/api-client'
import { serverErrorText } from '@/error-helpers'
import { useAppStore } from '@/stores/app'
import { isMacOS, IS_WAILS } from '@/platform'

// Section 07 holds what is about the desktop app itself: the window, the
// new-match hotkey it listens for while the game has focus, and where the
// current-match checklist shows. Reads the store
// directly, like SettingsProfiles.
//
// The two rows are gated differently, which is why the guard is per-row rather
// than on the section: close behavior is a Windows/Linux idea (macOS always
// keeps the app in the menu bar per platform convention, where ⌘Q quits), while
// the size reset needs a native window at all — server mode is a browser tab
// with nothing to resize.
const settingsStore = useSettingsStore()
const { exitOnClose } = storeToRefs(settingsStore)
const { toggleExitOnClose, resetWindowSize } = settingsStore

// navigator.userAgent is fixed for the session, so a one-time read is fine.
const isMac = isMacOS()
const isDesktop = IS_WAILS

const hotkey = useHotkeyRecorder()
const { status: hotkeyStatus, stateText: hotkeyStateText, recording, message: hotkeyMessage } = hotkey
const recorder = ref<HTMLButtonElement | null>(null)

const tracker = useCaptureTrackerQuery()
const placement = computed<CaptureTrackerPlacement>(() => tracker.data.value?.placement ?? 'masthead')
const PLACEMENTS: { value: CaptureTrackerPlacement, label: string }[] = [
  { value: 'masthead', label: 'Main window' },
  { value: 'window', label: 'Pop-out window' },
]
async function placeTracker(next: CaptureTrackerPlacement) {
  if (next === placement.value) return
  try {
    await setCaptureTracker(next)
  } catch (e) {
    useAppStore().setError(serverErrorText(e, 'Could not move the capture checklist'))
  }
}
async function startRecording() {
  hotkey.start()
  await nextTick()
  recorder.value?.focus()
}
</script>

<template>
  <section v-if="!isMac || isDesktop" id="sec-window" class="settings-section">
    <div class="section-header">
      <span class="section-num">07</span>
      <span class="section-slash" aria-hidden="true">/</span>
      <h3 class="section-title">
        Desktop
      </h3>
    </div>
    <div class="setting-rows">
      <div v-if="!isMac" class="setting-row">
        <div class="setting-info">
          <h4 class="setting-label">
            When you close the window
          </h4>
          <p class="setting-desc">
            By default Recall hides to the system tray so it keeps watching your
            screenshots folder in the background. Turn this on to
            <strong>quit Recall</strong> on close instead — note that
            auto-parsing then stops until you reopen the app.
          </p>
        </div>
        <div class="setting-control">
          <label class="big-switch" :class="{ on: exitOnClose }">
            <input
              type="checkbox"
              :checked="exitOnClose"
              data-testid="exit-on-close-toggle"
              aria-label="Quit Recall when the window closes"
              @change="toggleExitOnClose()"
            >
            <span class="big-switch-track"><span class="big-switch-knob" /></span>
            <span class="big-switch-state">{{ exitOnClose ? 'Quit' : 'Tray' }}</span>
          </label>
        </div>
      </div>
      <div class="setting-row" data-testid="capture-hotkey-row">
        <div class="setting-info">
          <h4 class="setting-label">
            New-match hotkey
          </h4>
          <p class="setting-desc">
            Press it in game once you have captured a match's screens, or as
            the next match loads. Recall never puts screenshots from either
            side of a press in the same match. Keep your screenshot tool on
            its own key: this one is Recall's alone while it runs.
          </p>
          <p class="setting-desc hotkey-state" aria-live="polite">
            {{ hotkeyStateText }}<template v-if="hotkeyMessage">
              {{ hotkeyMessage }}
            </template>
          </p>
        </div>
        <div class="setting-control hotkey-control">
          <button
            v-if="recording"
            ref="recorder"
            type="button"
            class="btn tiny hotkey-recorder"
            aria-label="Press the new hotkey, or Escape to cancel"
            @keydown="hotkey.onKeydown($event)"
            @blur="hotkey.cancel()"
          >
            Press keys…
          </button>
          <kbd v-else class="hotkey-value mono" data-testid="capture-hotkey-value">{{ hotkeyStatus?.accelerator || 'Off' }}</kbd>
          <div class="folder-btn-group">
            <button v-if="!recording" class="btn ghost tiny" type="button" @click="startRecording()">
              Rebind…
            </button>
            <button
              v-if="hotkeyStatus?.accelerator"
              class="btn ghost tiny"
              type="button"
              @click="hotkey.turnOff()"
            >
              Turn off
            </button>
            <button
              v-if="hotkeyStatus && hotkeyStatus.accelerator !== hotkeyStatus.default"
              class="btn ghost tiny reset-btn"
              type="button"
              :title="`Go back to ${hotkeyStatus.default}`"
              @click="hotkey.reset()"
            >
              Reset
            </button>
          </div>
        </div>
      </div>
      <div v-if="tracker.data.value?.window_supported" class="setting-row">
        <div class="setting-info">
          <h4 class="setting-label">
            Capture checklist
          </h4>
          <p class="setting-desc">
            Where the current match's screens show while Recall watches your
            folder. The pop-out is a small window that stays on top, for a
            second screen; it is an ordinary window, never drawn over the game.
            Closing it puts the checklist back in the main window.
          </p>
        </div>
        <div class="setting-control">
          <div class="segmented" role="radiogroup" aria-label="Capture checklist">
            <button
              v-for="option in PLACEMENTS"
              :key="option.value"
              type="button"
              role="radio"
              class="segmented-btn"
              :aria-checked="placement === option.value"
              @click="placeTracker(option.value)"
            >
              {{ option.label }}
            </button>
          </div>
        </div>
      </div>
      <div v-if="isDesktop" class="setting-row">
        <div class="setting-info">
          <h4 class="setting-label">
            Window size
          </h4>
          <p class="setting-desc">
            Recall opens at the size and position you last left it, on the
            monitor you left it on. Reset returns it to a comfortable share of
            the current display, centered — useful if it has ended up somewhere
            awkward, or if you have changed monitors.
          </p>
        </div>
        <div class="setting-control">
          <button
            class="btn ghost tiny reset-btn"
            data-testid="reset-window-size"
            title="Return the window to its default size and position"
            @click="resetWindowSize()"
          >
            Reset
          </button>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.hotkey-value {
  padding: var(--space-1) var(--space-2);
  border: 1px solid var(--hairline);
  border-radius: var(--radius);
  color: var(--text);
}
</style>
