<script setup lang="ts">
// About → Open-source licenses: every third-party component this build ships
// with the license and NOTICE texts its license requires to travel with it.
// The list is a few hundred KB, so it is fetched only once opened. Each
// component is a native <details> (role "group"), and its texts render only
// while it is open, so the collapsed list stays light. A component under the
// GPL or LGPL links its exact source, and the list then carries the server's
// written offer to provide that source on request.

import { ref } from 'vue'
import { useExternalLinks } from '@/composables/app/useExternalLinks'
import { useThirdPartyNoticesQuery } from '@/queries/system'

const { openComponentSource } = useExternalLinks()

const listOpen = ref(false)
const { data, isError, isPending } = useThirdPartyNoticesQuery(listOpen)

const openComponents = ref(new Set<string>())

function componentKey(c: { ecosystem: string, name: string, version: string }): string {
  return `${c.ecosystem}:${c.name}@${c.version}`
}

function onToggle(key: string, event: Event) {
  const next = new Set(openComponents.value)
  if ((event.target as HTMLDetailsElement).open) next.add(key)
  else next.delete(key)
  openComponents.value = next
}
</script>

<template>
  <div class="oss-licenses stack gap-2">
    <button
      type="button"
      class="about-link oss-toggle"
      :aria-expanded="listOpen ? 'true' : 'false'"
      aria-controls="oss-licenses-panel"
      @click="listOpen = !listOpen"
    >
      Open-source licenses
    </button>
    <div v-if="listOpen" id="oss-licenses-panel" class="oss-panel">
      <p v-if="isError" role="alert" class="oss-status">
        Couldn't load the license list.
      </p>
      <p v-else-if="isPending" class="oss-status">
        Loading…
      </p>
      <p v-else-if="!data?.included" class="oss-status">
        This development build carries no license list. Release builds list
        every third-party component they include.
      </p>
      <template v-else>
        <p class="oss-status">
          Recall includes these third-party components, each under its own license.
        </p>
        <p v-if="data.source_offer" class="oss-status">
          {{ data.source_offer }}
        </p>
        <ul class="oss-list" aria-label="Open-source licenses">
          <li v-for="c in data.components" :key="componentKey(c)">
            <details @toggle="onToggle(componentKey(c), $event)">
              <summary>
                <span class="oss-name">{{ c.name }}</span>
                {{ ' ' }}<span class="oss-version">{{ c.version }}</span>
                {{ ' ' }}<span class="oss-license">{{ c.license }}</span>
              </summary>
              <template v-if="openComponents.has(componentKey(c))">
                <button
                  v-if="c.source"
                  type="button"
                  class="about-link oss-source"
                  @click="openComponentSource(c.source)"
                >
                  Source ↗
                </button>
                <section v-for="t in c.texts" :key="t.file" class="oss-text">
                  <h4 class="eyebrow">
                    {{ t.file }}
                  </h4>
                  <pre>{{ t.body }}</pre>
                </section>
              </template>
            </details>
          </li>
        </ul>
      </template>
    </div>
  </div>
</template>

<style scoped>
.oss-toggle {
  align-self: flex-start;
}

.oss-panel {
  max-height: 22rem;
  overflow-y: auto;
  border: 1px solid var(--hairline);
  border-radius: var(--radius-md);
  padding: var(--space-2) var(--space-3);
}

.oss-status {
  margin: 0 0 var(--space-2);
  color: var(--text-dim);
  font-size: var(--type-xs);
}

.oss-list {
  list-style: none;
  margin: 0;
  padding: 0;
}

.oss-list summary {
  cursor: pointer;
  padding: var(--space-1) 0;
  font-size: var(--type-xs);
}

.oss-name {
  color: var(--text);
}

.oss-version,
.oss-license {
  color: var(--text-dim);
}

.oss-source {
  margin-bottom: var(--space-2);
}

.oss-text pre {
  margin: 0 0 var(--space-2);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  font-size: var(--type-2xs);
  color: var(--text-dim);
}
</style>
