<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'
import { storeToRefs } from 'pinia'

import { EventsOff, EventsOn } from '@/api-client'
import { playChime } from '@/composables/ingest/captureChime'
import { useCaptureChecklist, useNewMatchHint } from '@/composables/ingest/useCaptureChecklist'
import { useTheme } from '@/composables/settings/useTheme'
import { refreshCaptureChecklist } from '@/queries/capture'
import { useAppStore } from '@/stores/app'

// The pop-out match tracker: the whole of the second-screen window. The same
// checklist as the masthead strip, laid out to be read from across a desk —
// one screen per row, big enough to glance at between rounds.
//
// It is its own small app (main.ts mounts it for /?tracker), so it listens
// for the two events that move the checklist itself: a "new match" press —
// the in-game hotkey's above all — and the end of a parse.
const { chips, checklist, waiting, marking, mark } = useCaptureChecklist()
const { hint, title } = useNewMatchHint()
const { error } = storeToRefs(useAppStore())
useTheme()

const EVENTS = ['match-marked', 'run-finished'] as const

onMounted(() => {
  EventsOn('match-marked', () => {
    playChime('marked')
    void refreshCaptureChecklist()
  })
  EventsOn('run-finished', () => { void refreshCaptureChecklist() })
})
onBeforeUnmount(() => { for (const name of EVENTS) EventsOff(name) })
</script>

<template>
  <main class="tracker" aria-label="Match tracker">
    <header class="tracker-head">
      <h1 class="tracker-title">
        Current match
      </h1>
      <p v-if="waiting" class="tracker-note">
        waiting for screenshots
      </p>
      <p v-else-if="!checklist?.match_key" class="tracker-note">
        no screenshots yet
      </p>
    </header>
    <ul class="tracker-screens" aria-label="Current match screens" aria-live="polite">
      <li
        v-for="chip in chips"
        :key="chip.label"
        class="tracker-screen"
        :class="{ done: chip.count > 0, optional: chip.optional }"
      >
        <span class="tracker-tick" aria-hidden="true">{{ chip.count > 0 ? '✓' : '○' }}</span>
        <span class="tracker-label">{{ chip.label }}</span>
        <span v-if="chip.count > 1" class="tracker-count">×{{ chip.count }}</span>
        <span class="sr-only">{{ chip.status }}</span>
      </li>
    </ul>
    <button
      type="button"
      class="btn tracker-mark"
      :title="title"
      :aria-disabled="marking"
      @click="mark()"
    >
      New match<kbd v-if="hint" class="tracker-key" aria-hidden="true">{{ hint }}</kbd>
    </button>
    <p v-if="error" class="tracker-error" role="alert">
      {{ error }}
    </p>
  </main>
</template>

<style scoped>
.tracker {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
  min-height: 100vh;
  padding: var(--space-4);
  background: var(--bg);
  color: var(--text);
  font-family: var(--mono);
}

.tracker-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: var(--space-2);
}

.tracker-title {
  margin: 0;
  font-size: var(--type-xs);
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--text-dim);
}

.tracker-note {
  margin: 0;
  font-size: var(--type-2xs);
  color: var(--text-faint);
}

.tracker-screens {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  margin: 0;
  padding: 0;
  list-style: none;
}

.tracker-screen {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  font-size: var(--type-md);
  color: var(--text-faint);
}

.tracker-screen.done {
  color: var(--win);
  font-weight: 700;
}

.tracker-screen.optional:not(.done) {
  opacity: 0.6;
}

.tracker-tick {
  width: 1.5em;
  text-align: center;
}

.tracker-count {
  font-size: var(--type-sm);
}

.tracker-mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: var(--space-2);
  margin-top: auto;
}

.tracker-key {
  color: var(--text-faint);
  font-family: inherit;
}

.tracker-error {
  margin: 0;
  font-size: var(--type-2xs);
  color: var(--loss);
}
</style>
