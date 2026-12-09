<script setup lang="ts">
import { computed } from 'vue'

import { useCaptureChecklist } from '@/composables/ingest/useCaptureChecklist'
import { useCaptureHotkeyQuery } from '@/queries/capture'

// The masthead's capture aid, shown while the watcher runs: which post-match
// screens the current match has so far, and the "New match" press that starts
// the next one. The in-game hotkey presses the same marker; its binding is in
// the button's name so a player who never opens Settings still finds it.
const { checklist, chips, marking, mark } = useCaptureChecklist()
const hotkey = useCaptureHotkeyQuery()

const hotkeyHint = computed(() => {
  const status = hotkey.data.value
  return status?.state === 'active' ? status.accelerator : ''
})

const buttonTitle = computed(() => {
  const base = 'Start a new match: screenshots from now on never join the last one'
  return hotkeyHint.value ? `${base} (${hotkeyHint.value} in game)` : base
})

const waiting = computed(() => !!checklist.value?.marked_at && !checklist.value.match_key)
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
        <span class="sr-only">{{ chip.count > 0 ? 'captured' : (chip.optional ? 'not captured, competitive only' : 'not captured') }}</span>
      </li>
    </ul>
    <span v-if="waiting" class="cs-waiting">waiting for screenshots</span>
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

.cs-mark:hover,
.cs-mark:focus-visible {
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
