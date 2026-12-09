<script setup lang="ts">
import { computed } from 'vue'

import { useCaptureChecklist, useNewMatchHint } from '@/composables/ingest/useCaptureChecklist'
import { setCaptureTracker, useCaptureTrackerQuery } from '@/queries/capture'
import { serverErrorText } from '@/error-helpers'
import { useAppStore } from '@/stores/app'

// The masthead's capture aid, shown while the watcher runs: which post-match
// screens the current match has so far, and the "New match" press that starts
// the next one. The in-game hotkey presses the same marker; its binding is in
// the button's name so a player who never opens Settings still finds it.
// "Pop out" moves all of it into its own always-on-top window, for a player
// with a second screen.
const { chips, waiting, marking, mark } = useCaptureChecklist()
const { hint: hotkeyHint, title: buttonTitle } = useNewMatchHint()
const tracker = useCaptureTrackerQuery()
const canPopOut = computed(() => tracker.data.value?.window_supported === true)

async function popOut(): Promise<void> {
  try {
    await setCaptureTracker('window')
  } catch (e) {
    useAppStore().setError(serverErrorText(e, 'Could not open the match tracker window'))
  }
}
</script>

<template>
  <div class="capture-strip" role="group" aria-label="Current match captures">
    <button
      type="button"
      class="cs-mark"
      :title="buttonTitle"
      :aria-disabled="marking"
      @click="mark()"
    >
      New match<span v-if="hotkeyHint" class="cs-key" aria-hidden="true">{{ hotkeyHint }}</span>
    </button>
    <ul class="cs-chips" aria-live="polite">
      <li
        v-for="chip in chips"
        :key="chip.label"
        class="cs-chip"
        :class="{ done: chip.count > 0, optional: chip.optional }"
      >
        <span class="cs-chip-label">{{ chip.label }}</span><span v-if="chip.count > 1" class="cs-count"> ×{{ chip.count }}</span>
        <span class="sr-only">{{ chip.status }}</span>
      </li>
    </ul>
    <span v-if="waiting" class="cs-waiting">waiting for screenshots</span>
    <button
      v-if="canPopOut"
      type="button"
      class="cs-popout"
      aria-label="Pop out to its own window"
      title="Show this checklist in a small window that stays on top, for a second screen"
      @click="popOut()"
    >
      <span aria-hidden="true">⧉</span>
    </button>
  </div>
</template>

<style scoped>
.capture-strip {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  font-family: var(--mono);
  font-size: var(--type-2xs);
  letter-spacing: 0.12em;
  text-transform: uppercase;
  white-space: nowrap;
}

.cs-mark {
  display: inline-flex;
  align-items: center;
  gap: var(--space-1);
  padding: var(--space-1) var(--space-2);
  border: 1px solid var(--hairline);
  border-radius: var(--radius);
  background: transparent;
  color: var(--text-dim);
  font: inherit;
  letter-spacing: inherit;
  text-transform: inherit;
  cursor: pointer;
}

.cs-popout {
  padding: 0 var(--space-1);
  border: 0;
  background: transparent;
  color: var(--text-faint);
  font: inherit;
  cursor: pointer;
}

.cs-mark:hover,
.cs-mark:focus-visible,
.cs-popout:hover,
.cs-popout:focus-visible {
  border-color: var(--accent);
  color: var(--text);
}

.cs-mark[aria-disabled='true'] {
  opacity: 0.6;
  cursor: progress;
}

.cs-key {
  color: var(--text-faint);
}

.cs-chips {
  display: inline-flex;
  gap: var(--space-1);
  margin: 0;
  padding: 0;
  list-style: none;
}

.cs-chip {
  color: var(--text-faint);
}

.cs-chip.done {
  color: var(--win);
  font-weight: 700;
}

.cs-chip.optional:not(.done) {
  opacity: 0.6;
}

.cs-waiting {
  color: var(--text-faint);
  text-transform: none;
  letter-spacing: normal;
}
</style>
