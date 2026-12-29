<script setup lang="ts">
import { ref, computed } from 'vue'
import { storeToRefs } from 'pinia'

import ProbeChip from '@/components/settings/ProbeChip.vue'
import { useSettingsStore } from '@/stores/settings'

// Engine panel — Tesseract status display + Detect / Change / Reset
// button cluster mirroring the screenshots-dir affordances. On Windows the
// engine is the bundled one and the cluster is not rendered. Extracted
// from SettingsView so the status-chip + path-display state + probe-
// chip + unsupported-version warning all live with the component that
// renders them.
//
// `.engine-*` + `.warn-icon` + `.link-btn` scoped styles move too.

// Reads and writes the settings store directly — see SettingsAppearance.
const settingsStore = useSettingsStore()
const {
  tesseractReady,
  tesseractSupported,
  tesseractStatus,
  tesseractPickerBusy,
  tesseractProbing,
  tesseractProbeMessage,
  tesseractProbeStatus,
  tesseractProbeTried,
} = storeToRefs(settingsStore)

// Windows always runs the Tesseract the installer bundles: nothing to pick,
// detect or reset there.
const bundled = computed(() => tesseractStatus.value?.bundled === true)

// Reset is meaningful only when the current path differs from the
// platform default — there's no override to clear otherwise.
const hasOverride = computed(() =>
  !bundled.value
    && !!tesseractStatus.value
    && !!tesseractStatus.value.default
    && tesseractStatus.value.path !== tesseractStatus.value.default,
)

const engineState = computed(() => {
  if (!tesseractReady.value) return 'Not Found'
  return bundled.value ? 'Bundled' : 'Detected'
})

// Probe-chip dismissal — same shape as SettingsFolders. Reset every
// time a fresh probeMessage lands so a second Detect click re-opens
// the chip rather than leaving the stale "dismissed" state.
const probeDismissed = ref(false)
</script>

<template>
  <div id="sec-engine" class="settings-section">
    <div class="section-header">
      <span class="section-num">02</span>
      <span class="section-slash" aria-hidden="true">/</span>
      <h3 class="section-title">
        Engine
      </h3>
    </div>
    <div class="setting-rows">
      <div class="setting-row engine-row" :class="{ alert: tesseractReady === false }">
        <div class="setting-info">
          <h4 class="setting-label">
            Tesseract Binary
            <span class="setting-help" tabindex="0" role="note">
              <span class="setting-help-mark" aria-hidden="true">?</span>
              <span class="setting-help-label">About Tesseract</span>
              <span class="setting-help-pop" role="tooltip">
                Recall reads text out of your screenshots by calling the open-source Tesseract OCR engine. Install once per machine — Recall finds the binary on its own most of the time.
              </span>
            </span>
          </h4>
          <p class="setting-desc">
            Recall shells out to Tesseract to read text from your Overwatch screenshots.
            <template v-if="bundled">
              Recall installs its own copy of Tesseract beside the app and always uses it, so every install reads screenshots the same way.
            </template>
            <template v-else-if="tesseractStatus?.platform === 'darwin'">
              The Homebrew install lives under <code>/opt/homebrew/bin</code> (Apple Silicon) or <code>/usr/local/bin</code> (Intel).
            </template>
            <template v-else-if="tesseractStatus?.platform === 'linux'">
              The apt install lives at <code>/usr/bin</code>.
            </template>
          </p>
          <div v-if="tesseractStatus" class="engine-status" :class="{ ok: tesseractReady, fail: !tesseractReady }">
            <span class="engine-dot" aria-hidden="true" />
            <span class="engine-state">{{ engineState }}</span>
            <span v-if="tesseractReady && tesseractStatus.version" class="engine-version">v{{ tesseractStatus.version }}</span>
            <span class="engine-path mono" :title="tesseractStatus.path || ''">{{ tesseractStatus.path || '—' }}</span>
          </div>
          <p v-if="tesseractStatus && !tesseractReady && tesseractStatus.error" class="engine-error">
            {{ tesseractStatus.error }}
          </p>
          <div v-if="tesseractStatus && tesseractReady && !tesseractSupported" class="engine-unsupported-warn" role="status">
            <svg viewBox="0 0 24 24" width="14" height="14" aria-hidden="true" class="warn-icon">
              <path d="M12 2.6 L22.4 20.5 L1.6 20.5 Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" />
              <line x1="12" y1="10" x2="12" y2="15" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
              <circle cx="12" cy="17.5" r="1.2" fill="currentColor" />
            </svg>
            <span>
              Tesseract {{ tesseractStatus.version }} is not officially supported. Only version 5.x is tested with Recall.
              Proceed at your own caution — results may be incorrect.
            </span>
          </div>
          <p
            v-if="tesseractStatus && tesseractStatus.default && hasOverride"
            class="engine-meta"
          >
            Default for this platform · <code>{{ tesseractStatus.default }}</code>
          </p>
          <ProbeChip
            v-model:dismissed="probeDismissed"
            :message="tesseractProbeMessage"
            :status="tesseractProbeStatus"
            dismiss-label="Dismiss Tesseract detection result"
          />
          <details
            v-if="tesseractProbeStatus === 'blocked' && !probeDismissed && (tesseractProbeTried?.length ?? 0) > 0"
            class="probe-tried"
          >
            <summary>Looked in</summary>
            <ol class="probe-tried-list">
              <li v-for="(p, i) in (tesseractProbeTried ?? [])" :key="i" class="mono">
                {{ p }}
              </li>
            </ol>
          </details>
        </div>
        <div v-if="!bundled" class="setting-control engine-control">
          <div class="engine-btn-group">
            <!-- Detect: enabled + primary when not ready (the
                 recommended action — auto-find the binary); disabled
                 when ready (parallel with the screenshots-dir Detect
                 staying disabled once a folder is set). -->
            <button
              class="btn tiny detect-btn"
              :class="tesseractReady ? 'ghost' : 'primary'"
              :disabled="tesseractReady || tesseractProbing || tesseractPickerBusy"
              :title="tesseractReady ? 'Reset to platform default first to re-detect' : 'Search the usual install locations for Tesseract'"
              @click="settingsStore.detectTesseractBinary()"
            >
              <span v-if="tesseractProbing">Detecting…</span>
              <span v-else>Detect</span>
            </button>
            <button
              class="btn ghost tiny"
              :disabled="tesseractPickerBusy"
              @click="settingsStore.pickTesseractBinary()"
            >
              <span v-if="tesseractPickerBusy">Locating…</span>
              <span v-else>Change Binary…</span>
            </button>
            <button
              class="btn ghost tiny reset-btn"
              :disabled="!hasOverride || tesseractPickerBusy"
              :title="hasOverride ? 'Restore the platform default path' : 'Already using the platform default'"
              @click="settingsStore.resetTesseractPath()"
            >
              Reset
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.engine-row {
  transition: background var(--duration-med) ease;
}

.engine-row.alert {
  background: var(--loss-soft);
}

.engine-row.alert::before {
  background: var(--loss);
  box-shadow: 0 0 10px var(--loss-line);
}

.engine-status {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--space-3);
  margin-top: var(--space-3);
  padding: var(--space-2) var(--space-3);
  background: var(--surface-2);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  max-width: 100%;
}

.engine-status.ok {
  border-color: var(--win-line);
  background: var(--win-soft);
}

/* No tint of its own: the row around it is already alert-tinted, and a
   second --loss-soft layer pushed the loss-red label under AA on Day and
   High contrast. The surface keeps the label legible; the border and the
   pulsing dot carry the alarm. */
.engine-status.fail {
  border-color: var(--loss-line);
}

.engine-dot {
  flex-shrink: 0;
  width: 8px;
  height: 8px;
  background: var(--text-faint);
  border-radius: 50%;
}

.engine-status.ok .engine-dot {
  background: var(--win);
  box-shadow: 0 0 10px var(--win-line);
  animation: pulse-dot 2.4s ease-in-out infinite;
}

.engine-status.fail .engine-dot {
  background: var(--loss);
  box-shadow: 0 0 10px var(--loss-line);
  animation: pulse-dot 1.4s ease-in-out infinite;
}

.engine-state {
  font-family: var(--mono);
  font-size: var(--type-sm);
  font-weight: 700;
  letter-spacing: 0.22em;
  text-transform: uppercase;
}

.engine-status.ok .engine-state {
  color: var(--win);
}

.engine-status.fail .engine-state {
  color: var(--loss);
}

.engine-version {
  padding: var(--space-0-5) var(--space-2);
  background: var(--surface-3);
  font-family: var(--mono);
  font-size: var(--type-sm);
  color: var(--text-dim);
  font-feature-settings: "tnum";
  border-radius: var(--radius);
}

.engine-path {
  flex: 1 1 auto;
  min-width: 0;
  font-family: var(--mono);
  font-size: var(--type-sm);
  color: var(--text-dim);
  word-break: break-all;
  letter-spacing: 0;
}

.engine-error {
  margin-top: var(--space-2);
  max-width: 60ch;
  font-family: var(--body);
  font-size: var(--type-lg);
  color: var(--loss);
  line-height: 1.5;
}

.engine-meta {
  margin-top: var(--space-2);
  font-family: var(--mono);
  font-size: var(--type-sm);
  color: var(--text-faint);
  letter-spacing: 0.04em;
}

.engine-meta code {
  padding: var(--space-0-5) var(--space-1);
  background: var(--surface-2);
  font-family: var(--mono);
  font-size: var(--type-sm);
  color: var(--text-dim);
  border: 1px solid var(--border-soft);
  border-radius: var(--radius);
}

.engine-control {
  align-items: flex-end;
}

/* Three-button cluster mirroring SettingsFolders' .folder-btn-group. */
.engine-btn-group {
  display: inline-flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: var(--space-2);
}

.engine-btn-group .detect-btn:not(:disabled).primary {
  border-color: var(--accent);
}

.engine-btn-group .detect-btn:not(:disabled).ghost {
  border-color: var(--accent);
  color: var(--accent-text);
}

.engine-btn-group .detect-btn:not(:disabled).ghost:hover {
  background: var(--accent-soft);
  border-color: var(--accent);
}

.engine-unsupported-warn {
  display: flex;
  align-items: flex-start;
  gap: var(--space-2);
  margin-top: var(--space-2);
  padding: var(--space-2) var(--space-3);
  max-width: 60ch;
  background: color-mix(in srgb, var(--accent) 8%, transparent);
  border: 1px solid color-mix(in srgb, var(--accent) 40%, transparent);
  border-radius: var(--radius-surface);
  font-family: var(--body);
  font-size: var(--type-md);
  color: color-mix(in srgb, var(--accent) 80%, var(--text));
  line-height: 1.55;
}

.engine-unsupported-warn .warn-icon {
  flex-shrink: 0;
  margin-top: var(--space-0-5);
  color: var(--accent-text);
}

.link-btn {
  margin: 0;
  padding: 0;
  background: none;
  font: inherit;
  color: var(--accent-text);
  border: none;
  cursor: pointer;
  text-decoration: underline;
  text-underline-offset: 2px;
  text-decoration-color: var(--accent-soft);
  text-decoration-thickness: 1px;
  transition: text-decoration-color var(--duration-med) ease, color var(--duration-med) ease;
}

.link-btn:hover {
  text-decoration-color: var(--accent);
}

/* Light-mode override for .link-btn lives in app.css — see note
   above the .settings-section::after override for why. */
</style>
