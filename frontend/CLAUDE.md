# Frontend (`frontend/`)

This file is auto-loaded by Claude Code when working in `frontend/`.
Cross-cutting project context lives in the root `CLAUDE.md`. The **REST API
design** rules (verbs, status codes, response shapes, the 3-step
add-an-endpoint recipe) now live in `.claude/rules/api-design.md`, which
auto-loads when you touch `frontend/src/api.ts` (or `api/**` / `pkg/cmd/**`) —
read it before adding or changing any `/api/v1/...` call.

## TypeScript & Vue style

The [Vue 3 Style Guide](https://vuejs.org/style-guide/) is the baseline for
component conventions not covered here (naming, prop casing, SFC element
ordering). What follows is what Recall enforces on top, or has gotten wrong.

- **TypeScript / Vue**: idiomatic TS — no `any`, narrow types at boundaries
  (`Pick<>` or permissive interfaces so callers aren't forced to satisfy fields
  the function never reads). Composition API; composables for stateful logic.
  Pure helpers in `frontend/src/match/match-helpers.ts`, never inside an SFC's
  `<script setup>`. Apply the same naming discipline as Go: component props,
  composable returns, and helper functions should read like documentation.
  Follow the [Vue 3 Style Guide](https://vuejs.org/style-guide/) for component
  conventions not covered explicitly here (naming, prop casing, SFC element
  ordering).

- **Law of Demeter — accept what you read.** When a composable returns many
  refs/handlers, bundle them as a single typed prop (the `CardStateApi` /
  `FiltersApi` / `GroupingApi` pattern in `MatchesView.vue`) rather than
  threading 30 props through. Treat the bundle as opaque.

- **DRY with the rule of three.** Don't extract on the second occurrence — two
  is coincidence. The `useTheme` / `useWeekStart` / `useIncludeUndated` family
  earned the abstraction at three persisted-preference composables.

- **Accessibility is enforced, not aspirational.**
  `eslint-plugin-vuejs-accessibility` runs in `task lint`; the axe e2e suite
  (`frontend/tests/e2e/a11y/a11y.spec.ts`) fails `task test-e2e` on any WCAG 2.1
  A/AA violation across every theme × view combination. Keep both green:
  label every control, clear AA contrast on every surface AND on a token's
  own tint, preserve the skip link, focus traps, and keyboard operability.
  Detailed patterns live in `.claude/rules/a11y.md` and `frontend/CLAUDE.md`.

- **Deliberate npm version holds — behind latest for a reason, not neglect.**
  **typescript** `~6.0.x` here (tilde-pinned — typescript-eslint peers
  `typescript <6.1.0`; revisit when `npm view typescript-eslint
  peerDependencies` admits ≥6.1), while TS 7.1 does the type-checking from
  `typecheck/` (see *The TypeScript split* under Gotchas); **@playwright/test** exact pin (never a silent range resolve — 1.61's
  Linux WebKit crashed two e2e specs on CI; verify both WebKit specs per bump);
  **@axe-core/playwright** exact pin (a minor release adds WCAG rules — 4.14's
  `label-content-name-mismatch` failed 45 a11y specs — so bump it deliberately
  and fix the new rule's findings in the same PR; Dependabot ignores it);
  **@hey-api/openapi-ts** exact pin (ships hundreds of 0.x versions — pick one
  deliberately, ≥7 days old, regenerate + diff `src/client`); the **13
  `@tiptap/*` packages** are exact-pinned and move in lockstep — `@tiptap/pm` is
  a single ProseMirror bundle every extension resolves its `prosemirror-*` peers
  through, so a split set loads two copies of `prosemirror-model` and every
  `instanceof Node` check quietly starts answering false (bump all 13 in one
  commit, then run the 34-case fixture suites in `note-tiptap.test.ts`). The
  two menu extensions, `@tiptap/extension-bubble-menu` and
  `@tiptap/extension-floating-menu`, are NOT pinned here: `@tiptap/vue-3`
  declares them as exact optional dependencies, so they follow it. They used
  to carry `overrides` entries, and since Dependabot never edits `overrides`,
  every tiptap bump left them a version behind, nested under `@tiptap/vue-3`
  with unmet core/pm peers. Don't add them back. CI's lint job runs `npm ls`,
  which fails on any split set. Every **`overrides` entry** pins a
  transitive-CVE fix (drop it once the direct dep ships a fixed tree). `.github/dependabot.yml` ignores typescript `>=6.1`,
  `@wailsio/runtime` and `@axe-core/playwright` so a hold never blocks the
  combined weekly PR — lift a hold by deleting its ignore in the same change.
  The wails trio spans both ecosystems and stays in the root file.

## Architecture

Vue 3 + composition API. No router. Cross-cutting state lives in **Pinia**
domain stores under `frontend/src/stores/` — `useAppStore` (view/nav, error
banner, version, update-check, dataLocation), `useMatchesStore` (records +
derived triage lists, the narrow/anchor filter cluster, the dossier-feeding
narrowedRecords), `useParseStore` (the parse-run lifecycle, ignored
screenshots, the pending/failed folder ledgers), `useDatabaseStore`
(clear/backup/restore/import — the whole-database operations, NOT
preferences), `useSettingsStore` (Tesseract/OCR engine, folder-watch,
screenshots-dir, theme), `useCoachStore` (the coach's open session) +
`useCoachReturnsStore` (the player's inbox of returned notes), and
`useUiStore` (detail-panel selection, screenshot preview/lightbox, card
focus, the narrow-panel + manual-match modal open-flags). `App.vue` is a thin **declarative shell** (~70
code lines, hard-capped at 200 — see "App.vue is the shell" below): it reads a
few store refs, wires the App-shell composables (`composables/app/`), and renders
the chrome (`AppMasthead`, the banners, `ParseStatusBar`) + one of four view SFCs
via `<XxxView v-if="appStore.view === '…'" />` (`SettingsView`, `IngestView`,
`MatchesView`, `UnknownMapsView`, each in its feature folder under
`frontend/src/components/`) + `AppOverlays` — **all** of which read the stores
directly (zero prop/emit drilling; the overlay cluster takes no prop bundle). It
owns **no** business logic: the boot coordinator lives in `useAppBoot` (on-mount
fan-out into each store's loaders + the non-dismissible Startup-failure modal),
keyboard wiring in
`useAppKeyboard`, the first-run gate in `useFirstRun`, the anchor toast in
`useAnchorToast`, the tour bridge in `useOnboardingTourBridge`; the SSE event
stream is wired by `useServerEvents` into the parse store, which owns the
parse lifecycle it drives.

**Store conventions (mirror the existing stores):** setup-style stores
(`defineStore('x', () => {…})`) ARE composables with a global instance — migrate
a *global* state composable by wrapping its body; consumers read state via
`storeToRefs(store)` and actions off the store directly (the SAME local names
keep call sites stable). Two gotchas, both load-bearing: (1) **`markRaw` any
composable *bundle* you expose** (the narrow API, `selection`, etc.) — Pinia's
`reactive()` store deep-unwraps nested refs and would turn `narrow.narrowedRecords`
(a Ref) into a bare value; `markRaw` keeps the inner refs intact + reactive. (2)
**Composables that use component lifecycle** (`usePersistedRef` → `onMounted`)
only work in a store because it binds to App's lifecycle on first use —
fragile for isolated tests (the matches store now builds the dossier with
`useWeekStart` under exactly this caveat: tests must seed the pref before
the store first runs). Per-instance/utility
composables (`useModalFocusTrap`, `useDragReorder`, `useWidgetConfig`, the
per-row/table view state) STAY composables — a singleton store would break them.
Tests seed stores via `setActivePinia(createPinia())` (+ `renderApp`/`renderWidget`
install a Pinia). Per-card UI state still flows to MatchesView + UnknownMapsView
via the `CardStateApi` bundle exported from MatchesView.vue.

**Vue 3 + Pinia thin-shell is the desired architecture — keep it that way.** This
is the target for all new work, not just a description of today's state. **App.vue
is the shell**: ≤200 *code* lines (comments excluded), no business logic, no
`onMounted`, no orchestration. New cross-cutting state goes in a store; new
App-shell wiring (lifecycle, keyboard, boot, a gated modal) goes in a
`composables/app/` composable App calls; a new view affordance is wired by the
view reading the store directly. Choose a **composable over a store action** when
the logic uses component lifecycle (`onMounted`) or would create an app↔domain
store import cycle — `useAppBoot` fans into the matches/settings stores' loaders
without coupling their modules; a `boot()` action on the app store would have.

**Migrate a component off props/emits by having it read the stores** (proven
across all four views + `AppMasthead`): read the stores into locals with the SAME
names the template uses (top-level refs auto-unwrap, so the template is
untouched), replace each `emit('x', …)` with the matching store action or
UI-store flag, then delete `defineProps`/`defineEmits`. Components read stores
**directly** — App does not prop-drill data down or wire mutation emits back up.
**UI open-state** (the detail-panel `selection`, screenshot `preview`,
`cardFocus`, the narrow-panel + manual-match flags) lives in `useUiStore`; App's
`backgroundFrozen` reads the flags and the owning view flips them.

**The `@/api-client` seam**: every store / composable / SFC imports its api
*functions* from `@/api-client`, NOT `@/api`. `api-client.ts` wraps `@/api` and
delegates each call to a runtime `backing` (default = the real `@/api`), so a
test swaps the whole api with `setApiBacking(mock)` instead of a module mock.
Types still come from `@/api` (re-exported by `@/api-client` too). New api
function → call it via `@/api-client`. (This replaced the multi-fork App.test
`@/api` flake + the `vi.doMock`/`resetModules`/`doUnmock` dance.)
Underneath the seam, `api.ts` is a thin named-function facade over the
**@hey-api/openapi-ts generated SDK** in `src/client/` (regenerated by
`task gen-types`; ONE fetch transport in both desktop and server modes —
the Wails asset server serves the same REST mux). The surviving dual-mode
surface (native dialogs, the events bridge, binary import/export, OpenURL)
lives in `api-platform.ts`; `ApiError` + the problem+json mapping in
`api-error.ts`; the SDK-envelope helpers in `api-unwrap.ts`. Even the
binary paths go through the SDK — only their DOM plumbing (`<a download>`,
`<input type=file>`) is hand-written.

**`IS_WAILS` (from `@/platform`) is the ONE runtime detector — never
re-derive it.** It keys off the serving origin (`wails:` scheme on macOS,
`wails.localhost` host on Windows). A `navigator.userAgent.includes('wails')`
copy reads **false in the Windows desktop build** — Wails appends that
marker to outgoing request headers only, never to the JS-visible UA — which
is how every API call once 404'd on the shipped platform, and how a
context-menu item later went missing there. Import the constant; do not
write a local one-liner. It lives in the dependency-free `@/platform` leaf
(not `api-platform.ts`, which pulls the generated SDK + the Wails runtime)
so leaf components can read it without dragging the api chain into their
chunk — that import weight is exactly why the duplicated one-liners existed.
`platform.test.ts` pins the origin matrix.

**The query layer (`src/queries/`)**: server state lives in the
**@tanstack/vue-query** cache, not in store refs. `queries/client.ts` owns
the singleton QueryClient (defaults pinned by `queries/client.test.ts`:
retry off, staleTime/gcTime Infinity, focus/reconnect refetch off,
networkMode 'always' — these ARE the no-network-on-mount rule and the e2e
request-count parity, don't loosen them casually); `queries/keys.ts` is the
key taxonomy. Query composables pass the client explicitly (2nd argument)
because observers are created during Pinia store setup, where inject()
isn't available. Stores host app-lifetime observers and expose SAME-NAMED
computeds so `storeToRefs` consumers never changed; a query opts into the
global error banner via `meta: { banner: '…' }` (identity-stable Retry
lives in the QueryCache handlers). Mutations invalidate/refetch their
NARROW scope — a match edit refetches only `qk.matches`; see
`useMatchActions` for the sanctioned scopes. Profile switches still
`window.location.reload()`, which discards the whole cache by design.

**Testing a store-reading component**: `vi.mock('@/api', …)` with `importOriginal`
overriding only the calls the test drives, `setActivePinia(createPinia())`, seed
the stores via their setters / direct state mutation, `vi.spyOn(store, 'action')`
BEFORE render, then assert the spies / api mock / store state — never the
render result's `emitted(...)` (that's for prop/emit leaf components). (A
hoisted `vi.mock('@/api')` still works — it flows through `api-client`'s real
import.) App-level tests through `renderApp` install the mock with
`setApiBacking()` on the seam — leak-immune, no module-mock dance;
`mockedApi()` returns the installed mock for call-count assertions.

**File layout — group by feature, not flat.** `components/` and `composables/`
are organized into feature subfolders, not one giant flat directory:
`components/<feature>/` (`matches/`, `settings/`, `unknown/`, `ingest/`,
`onboarding/`, `update/`, `dashboard/` — owning the widget set, nested under
`dashboard/widgets/` —, `app/` — the App-shell chrome (`AppMasthead` and its
`masthead/` pieces, the app-level modals + banners) —, `shared/`) and the
matching `composables/<feature>/`, with `shared/` holding only what more than
one feature reads (`FilterCombobox`, `TypeaheadDropdown`; on the composable
side the persisted-ref substrate plus `shared/keyboard/` and `shared/media/`).
**A file used by exactly one feature does not belong in `shared/`** — that is
how both `shared/` folders became junk drawers the first time. Colocate
a feature's UI with its state. Per the root `CLAUDE.md` *Package & directory
size* rule, each of these directories carries a declared file budget in
`scripts/ci/package-size-budgets.txt` — read the number there, and run
`task package-size-audit` to see where a folder stands. `ls` stays the source of
truth for *what is in* a folder; don't enumerate files here. (The two trees are
not required to mirror: `composables/profile/` has no components counterpart,
and a feature folder appears on the composables side only once a composable is
genuinely feature-specific — `composables/unknown/` held nothing until
`useArmedAction` earned it.)

**Imports use the `@/` alias** (`@/` → `frontend/src/`) — the canonical Vue
convention, configured in `vite.config.ts` + `vitest.config.ts` (`resolve.alias`)
and `tsconfig.json` (`paths`). Import intra-`src` modules as
`@/components/<feature>/Foo.vue`, `@/composables/<feature>/useFoo`, `@/match/match-helpers`, … —
never with relative `../` chains. Location-independent paths are what let a file
move between feature folders without rewriting its own imports (the whole point
of the regroup). eslint needs no resolver plugin — its rule set never resolves
import targets; TypeScript and knip read the tsconfig `paths` natively. `vi.doMock`
targets must use the same `@/` id as the code under test (e.g. `@/api`) so the
mock matches.

**Layering rule:**

- **Pure helpers** (date formatting, screenshot-type detection, hero
  sorting, …) go in `@/match/` (e.g. `match-helpers.ts`) with a Vitest case.
- **Stateful logic** goes in a composable under `composables/`. Don't
  define either inside an SFC's `<script setup>`.

Composables fall into three groups; mirror the matching exemplar when adding
one. `ls frontend/src/composables/**/*.ts` is the source of truth — don't enumerate
them here.

- **Persisted-preference family** — `ref(default)` + `setX(next)` that writes
  localStorage + an `onMounted` reader. Add a new pref by copying one, and have
  `renderApp`'s `MountOverrides` seed the matching localStorage key for SFC tests.
  Exemplar: `useTheme`. The shared body lives in `usePersistedRef` — it eager-
  hydrates at setup time (so first render reflects the persisted value) AND
  broadcasts a custom `recall-pref-changed` event on every successful `set()`
  so SIBLING instances of the same key re-hydrate in place. The widget-config
  popover (`WidgetConfigPopover.vue`) relies on this to push saves into the
  widget's own `useWidgetConfig` instance without coupling them through a
  parent-level write path.

- **Per-widget config (`useWidgetConfig`)** — the persisted-pref family applied
  per widget id, keyed on `localStorage['recall.dashboard.widget-config.<id>']`.
  Each `WidgetDef` in `dashboard/widgets.ts` declares a `config:
  WidgetConfigSchema<T>` field (use `EMPTY_SCHEMA` for knob-less widgets,
  `makeSchema([...])` for the rest). The schema's `fields[]` array drives both
  the runtime validator AND the auto-generated form in the gear-icon popover —
  three field kinds: `integer-choice`, `enum`, `boolean`. Widget SFCs call
  `useDossier()` + `useWidgetConfig(id, schema)` in their own `<script setup>`
  and pull their slice via the dossier's query helpers (the dashboard
  panel-options pattern). To add a new configurable knob: extend the widget's schema, the
  widget reads `config.value.<knob>`, the popover renders the new field
  automatically. Tests use `renderWidget(Component, { dossier, configSeed })`
  from `@/test-utils`.
- **Pure stateful** — view-local filter/sort/derived state exposed as refs +
  computeds. Exemplar: `useMatchesNarrow` (the Matches-view narrow — search,
  picked maps/heroes/roles/results/tags/map-types, preset + custom date range,
  leaver handling, dual min-play thresholds, includeUnknown, plus
  `narrowedRecords` / `anyNarrow` / `activeClauseCount`). `useTabKeyboardNav` is
  the WAI-ARIA exemplar: an Arrow/Home/End cycle over `TAB_ORDER`.
- **Session-scoped fetch** — module-singleton that fetches once per session.
  Exemplar: `useOWData` (`/api/v1/system/reference-data` for canonical hero/map
  display names).

The entire frontend is TypeScript (`allowJs: false`); ESLint uses
`typescript-eslint` (`tseslint.config()` in `eslint.config.js`) with
`parserOptions.parser: tseslint.parser` wired in for `.vue` files.
Template access to `Record<string, Ref<string[]>>` filter state goes
through `filterList(field)` / `filterSearchStr(field)` helpers to
satisfy `noUncheckedIndexedAccess` without littering the template
with `!` or `??`.

**`npm run typecheck` is the type-check source of truth — not typescript-eslint.**
It runs TypeScript 7.1 from `typecheck/` (see *The TypeScript split* under
Gotchas), with `@vue/content-mapper` checking `.vue` files. The type-aware
ESLint rules run a *separate* TS 6 program (`projectService`) that can't fully
resolve this codebase's large Pinia setup-store + openapi-generated (`@/api`)
types, so they disagree with the type-check at those boundaries — reporting
"type could not be resolved" / phantom-`any` where the type-check resolves the
type correctly. **When a type-aware rule flags — or its `--fix` removes —
something the type-check accepts, eslint is wrong.** Never `eslint --fix` a
sweep of type-aware findings, or suppress one, without running
`npm run typecheck` first; a `--fix` once silently stripped load-bearing `as`
casts and broke the build. This is why `no-unsafe-*`,
`no-unnecessary-type-assertion`, and `require-await` are deliberately off
(per-rule rationale in `eslint.config.js`); the 16 enabled type-checked rules
are the ones that agree with the type-check. Corollary:
**don't export a shared type from a `.vue` `<script>`** — typescript-eslint
can't resolve a type across the SFC boundary (it reads as an error/`any`
type); put it in a sibling `.ts` module (e.g. `parse-progress.ts`).

## State

The frontend half of the rule in `pkg/CLAUDE.md`'s **State** section.
Exemplar: the parse run, `composables/ingest/parseRunMachine.ts`.

- **A discriminated union on `status`, with one transition function.**
  `stepParseRun(state, event)` returns the next state plus at most one effect
  (`ended`), or a refusal (`stale`, `illegal`) that leaves the state as it
  was. Nothing else assigns the state. Switch on `status` and let
  `switch-exhaustiveness-check` keep the cases complete.
- **The store derives, it does not mirror.** `parseBusy`, `cancelingParse`
  and `parseProgress` are computeds over the one state. A second ref that
  must be kept in step is how the old Stop button stuck on "Canceling…".
- **Events and resync reads carry their run.** Every server event names its
  `run_id`, and a resync snapshot is applied with the generation it was read
  at, so a late tick, a replayed end, or a GET that resolves after the run
  ended changes nothing.
- **Server truth stays in vue-query; the machine holds only what the client
  knows that the server does not:** that its own start is in flight, that
  its own Stop was pressed.
- **A control that swaps in place for its opposite is held after the swap**,
  so the second click of a double-click (or Enter pressed twice) cannot land
  on it. One helper: `useSwapHold()` (`SWAP_HOLD_MS`) — call `hold()` at the
  swap, render the replacement `aria-disabled` while `held` (not `disabled`,
  which drops the focus a keyboard user was just handed) and refuse in the
  handler. Run/Stop, every arm/confirm and coach End use it; the Unknown tab's
  one-button Dismiss keeps the same hold per key in `useArmedAction`.
- **One write in flight per key.** An autosaved field goes through the
  per-key queue in `useCoachAutosave` (`idle | queued | saving | saved |
  error`, stepped by `stepSave`): a newer edit replaces the waiting write and
  never starts while an older one is on the wire, and "saved" is never shown
  over an edit still settling. A write captures its target when it is
  QUEUED (the review drafts' `writes()` binds the open sitting then), and a
  key deleted before its write went out cancels it.
- **A late answer names what it answers for.** Where a read or an async
  load can land after the user has moved on (a preflight, a lazy chunk, a
  count read before a switch), it carries a generation or sequence number
  and is dropped when it no longer matches — `useParseReport`,
  `onTourActiveChange`, `stepSwitcher`.
- **A write lands in the cache, not in a copy.** The settings store's
  server-backed values are `settingRef`s over their query entries; a write
  goes through `writeSetting`, which also makes a read already in flight
  answer with the written value rather than its stale one.

## Styles

Component-specific styles live in each leaf SFC's own `<style scoped>`
block (Vue rewrites every selector with a `[data-v-<hash>]` attribute
so the rule only matches that component's template).

Cross-cutting styles live under `frontend/src/styles/`. `app.css` is a thin `@import` index over topical files (`tokens`, `themes`, `layout`, `chrome`, `masthead`, `buttons`, `menu`, `states`, `badges`, `nav`, `settings`, `system-alert`, `responsive`, `overrides`, `components`) — **the `@import` order IS the cascade order; keep it.** These hold custom properties, font-faces, theme overrides, the `.btn` / `.badge` / `.chev` / `.length` / `.clickable` families, shared empty-state selectors, `.section-*` / `.setting-*` / `.settings-*` (across Settings/Ingest/Unknown), `.slot-chip` / `.slot-dot` (UnknownMapsView), the `.source-*` family, etc. Add a global rule to the matching topical file; create a new one + `@import` it (in cascade position) for a genuinely new family.

When migrating a rule to scoped, check all eight component templates first — if more than one references it, keep it in `app.css`. `@keyframes` in scoped blocks get their NAME hashed, so animations used by multiple components must live in `app.css` (`pulse-dot` is canonical — used by ParseProgressPanel + IngestView).

**One visual concept = one rule.** The small uppercase kicker had grown 40+
near-identical definitions (`.kpi-eyebrow`, `.breakdown-eyebrow`,
`.np-section-eyebrow`, …) across 6 font sizes and 6 letter-spacings before it was
collapsed to `.eyebrow` (+ `.accent` / `.alert` modifiers) in `badges.css`.
Components add `eyebrow` for the type and keep their own class only for LAYOUT.
Reach for the shared class; if a new variant seems needed, add a modifier rather
than a parallel family. `tests/e2e/a11y/a11y-theme-snapshot.spec.ts` records the set
of DISTINCT computed values per family, so a reintroduced one-off shows up as a
snapshot diff that has to be justified.

**The paper family is a SURFACE, not a palette.** `styles/paper.css` gives the
coaching session its ink-on-paper look, and `.paper` works by re-mapping
`--text*`, `--accent-text`, `--win|loss|draw` and `--hairline` to the ink/paper
tokens **inside itself** — so `.eyebrow`, `.badge`, `.score-num` and
`MatchRankBlock` render correctly on paper with no parallel rules to keep in
sync. Put a component on paper by adding `.paper`, never by restyling its type.
Per-theme differences are token overrides only (`--paper`, `--ink`, …), which is
what keeps `check-css-theme-leak` green. Two traps already paid for: `--accent`
is unreadable on paper (use `--paper-accent`), and `--text-mute` drops to 3.98:1
on Day's darker surfaces — small content text takes `--text-dim`.

**Layout primitives: `.stack` and `.cluster`** (`styles/layout.css`). A plain
column or centered row whose gap sits ON the spacing scale takes the class
(`class="x stack gap-1"`) instead of re-spelling `display:flex` in its scoped
block; `--space-2` is the default gap, a `gap-N` modifier sets another stop.
Baseline/flex-end alignment and breakpoint variants stay scoped, and a new
`gap-N` modifier lands with its first caller. Not in the standalone recap/coach-sheet pages, which never load
app.css.

**Shared control families — reach for these before writing a scoped copy.**
Each one replaced several per-view copies that had drifted apart:

- **Popover menus** (`styles/menu.css`): `.menu-panel` + `.menu-item` (+ the
  `.menu-caps` voice, `.is-danger`) + `.menu-sep`. A component keeps only
  where its panel sits (position, offset, z-index, min-width). Elevation is
  `--shadow-popover`.
- **Mono buttons** (`buttons.css`): `.btn-mono`, the compact console-voice
  action, used by every such button in the app. The bare class is the quiet
  secondary; `.is-primary` / `.is-accent` / `.is-danger` / `.is-danger-fill` /
  `.is-text` pick the role, and `.is-sm` / `.is-lg` the size. A component
  keeps only its own positioning or a genuinely unique state.
- **Segmented control** (`buttons.css`): `.segmented` around `.segmented-btn`
  children (`.segmented.is-sm` for toolbars). The selected look keys off
  `aria-pressed="true"` or, in a `role="radiogroup"`, `aria-checked="true"`,
  so never add a parallel `:class="{ active }"` for it.

**A rule in a parent's `<style scoped>` never reaches a child component's
markup.** Only the child's root element gets the parent's scope hash. Settings
shipped this bug: the armed-row, confirm-group and status-meta rules sat in
`SettingsView` while the rows rendered inside the section components, so an
armed destructive row looked idle on every theme but Day. A style two
components share goes in a `styles/*.css` file, not in their common
parent.

**Use the design tokens — stylelint enforces it.**
`scale-unlimited/declaration-strict-value` fails the build on a literal for any
`*-color`, `fill`, `stroke`, `font-size`, `border-radius`,
`transition-duration`, or any `padding*`/`margin*`/`gap`. The scales live in `styles/tokens.css` (per-theme values
in `themes.css`): `--type-4xs … --type-7xl` (14 stops, 0.5–1.65rem), `--space-0-5
… --space-16` (a 4px grid named by multiple: `-2` is 8px, `-12` is 48px; write a
negative as `calc(-1 * var(--space-N))`), `--radius-hair/-/-md/-lg/-surface/-overlay/-pill` (pick a
radius by role: controls take the small ones, cards/panels `-surface`, anything
floating `-overlay`), `--duration-instant … -hero`, and the elevation scale
`--shadow-raised / -floating / -popover / -overlay` (+ `-drawer-left/-right`,
`-dock-bottom` for edge-docked surfaces) — pick a shadow by what the surface IS,
never by tuning geometry. Stylelint can't police shadows (any `var()` passes its
token rule), so `scripts/ci/check-css-tokens.sh` does: px shadow geometry in the
shadow tint outside `tokens.css` fails. Rings, insets and state glows are not
elevation and stay literal.
Anything derived from a token passes, so `color-mix(in srgb, var(--accent) 22%,
transparent)` and `rgb(var(--shadow-rgb) / 55%)` are fine. Exempt by design:
display type ≥1.8rem (per-surface editorial, not scale points), `em` units,
spacing in `%`/viewport/`ch` units or a `1px` hairline offset,
`@keyframes`/`animation` timings, and the definition files themselves. A genuine
one-off gets a `stylelint-disable-next-line … --` with the reason, not a config
loosening.

**`--accent` is the CHROME token; `--accent-text` is the TYPE token.** Under
Day, `--accent` is the bright OW orange at 1.9:1 on cream — fine for a border,
fill or glow, unreadable as text. They're identical under the three dark themes,
so the distinction only bites on Day and is easy to get wrong. Same shape for
`--primary-text-on-accent` / `--primary-text-on-danger` (text sitting ON a
colored fill) and `--on-dark-plate` (text on the brand-gray tile, which stays
dark under every theme).

**New colors must clear AA on every surface AND on their own tint.** Check
against `--surface`, `--surface-2`, `--surface-3`, `--bg` — and, for a token
used as text over its own soft variant (a win chip is `color: var(--win)` on
`background: var(--win-soft)`), against that composite too. That last case is
what put Day's win/loss/draw at 3.8–4.2:1 for a long time.

**Theme overrides DO NOT belong in `<style scoped>`.** The Vue compiler
miscompiles the `:global(X) .y { … }` partial form — it strips `.y` and emits a
bare `X { … }`, so `:global([data-theme="day"]) .link-btn { … }` becomes
`[data-theme="day"] { … }` matching `<html>` directly and polluting the whole
page once mounted (scoped tags persist in `<head>` after unmount). Put
theme-conditional rules in a `styles/*.css` file under a parent id
(`[data-theme="day"] #panel-settings .x`). **`scripts/ci/check-css-theme-leak.sh`
is the gate** (`task check-css-themes`, and a CI step): it fails on any bare
`[data-theme=X]{…}` block that sets real properties — palette blocks setting only
`--*` are fine — and on any rule targeting a theme mode `useTheme` never writes.
It replaced a manual `grep -c '^\[data-theme=light\]{'` that was anchored with
`^` against Vite's minified single-line CSS and so reported 0 while three real
leaks shipped.

**Theme set is Day / Dark / Night / High contrast**, stored under
`recall.theme`. Legacy values (`light`, `ow-light`, `ow-dark`) are silently
migrated by `useTheme.parseTheme` so saved prefs survive; `dark` is
intentionally NOT migrated (the string is reused by the OW-gray palette).
Palette + contrast reasoning is in the A11y section below.

**Custom fonts.** `frontend/src/style.css` registers `Big Noodle Too Oblique` (hero/map names + view headings) and `OW Wordmark` (masthead). Fallback chain: licensed `local()` → Google Fonts lookalikes (Barlow Condensed italic, Russo One). The proprietary cuts aren't redistributable, so there's no bundled `.woff2` (the old `url('./assets/fonts/*')` refs were dead in every shipped build and produced vite "didn't resolve" warnings; removed). `Futura No. 2 Demi` is declared but unused (previous "editorial Settings" scope removed — read washed-out against Big Noodle on cream). Don't reintroduce per-view typeface overrides without checking glyph density.

## App.vue concerns

State concerns — now owned by the Pinia domain stores (see Architecture) and
read directly by App.vue + the views; the notes below describe the behavior,
not the wiring:

- **Every view is a tab — `ViewId = TabId`.** The coaching Film Room used to be
  the one view outside the tablist (`ViewId = TabId | 'coach'`, a masthead
  `rovingTab` hack, an off-list fallback in `useTabKeyboardNav`); it now renders
  INSIDE the 07 Reviews tab (`ReviewsView` shows the room while a coach session
  is active, the index otherwise). The masthead is a `v-for` over `TABS`
  (derived from `TAB_ORDER` + `TAB_LABELS` in `useTabKeyboardNav.ts`) — a new
  tab is one entry there plus its lazy view; the number is the index. Don't
  reintroduce a view id that is not in `TAB_ORDER`.
- **`useWriteGate()` is the one place writes are refused.** `writesLocked =
  isReadOnly || sessionActive`; every writer calls `guardWrite()` first and every
  affordance that could start a write disables with `lockReason` in its title.
  The frontend gate is defense in depth — the server refuses the same writes with
  a 409 — but a button that stays enabled is still a lie to the user.
- **Nav** — seven tabs, in `TAB_ORDER`: Settings (01), Parse (02) (internal id still `'ingest'`; `IngestView.vue` only the label changed), Matches (03) default landing, Unknown (04) triage, Compare (05), Elo Calculator (06), Reviews (07 — the review cycle, and the film room while a coach session is open). Settings owns all config (Folders/Engine/Appearance/Calendar/Backup & Restore + collapsible Advanced). Parse is just the operational loop (Watch + Manual Parse + progress panel) — don't add config rows there. Parse heading state-machine deep-links to Settings → Engine/Folders on missing-Tesseract / unset-folder.
- **Matches view layout** — `MatchesView.vue` is a *set workspace*: dossier (active-clause chips + W/L/D + customizable widget grid via `useMatchesDossier` + per-widget config) at top, Campaign Log (heatmap + brushable sparkline via `MatchTimelineHeader`) in the middle, compact `.leaf-row` list below with sort + Y/M/W/D grouping via `useMatchesGroup`. The left-side *"Narrow this set"* panel mirrors `MatchDetailPanel`'s modal contract (focus trap, Esc, backdrop, `inert` + `aria-hidden` on the background container while open) and consolidates every filter dimension into one place — search, date range (preset + custom), map/map-type/hero/role/result/tags, leaver handling, dual min-play thresholds, include-unknown toggle. State lives in `useMatchesNarrow`; the Map + Hero pickers reuse the `FilterCombobox` component (typeahead + selected-pill row + dropdown listbox with role="option" + aria-selected). Hero filter is **broad match** against the primary `data.hero` AND every `data.heroes_played[]` entry.

- **Dossier as data source (dashboard panel-options pattern)** — `useMatchesDossier` exposes two tiers: **bedrock refs** (no per-widget config: `wld`, `winrate`, `totalTimePlayed`, `averageKDA`, `reviewedCount`, `daysSinceLastReview`, `wldSinceLastReview`, `currentStreak`, `longestWinStreak`, `topRoles`) and **parameterized query helpers** (config-driven: `topByCount`, `topHeroesByMinutes`, `mostPlayedHero`, `bestWinrateHero`, `timeOfDayBuckets`, `dayOfWeekBuckets`, `recentResults`). Each helper accepts `MaybeRefOrGetter<Opts>` so widgets can wire reactive config through. `MatchesView` calls `provideDossier(useMatchesDossier(...))` once; widgets `inject` via `useDossier()` and pull only the slice they render. No HTTP per widget — the dossier is one in-memory aggregation over the narrowed records. New aggregate metrics go HERE, not into a separate computed in MatchesView; consumers reach them through the inject seam.
- **Date filter** places rows via `matchTime()` — SUMMARY `data.date`+`finished_at`, else the match key's capture timestamp, else bare `data.date`; optional HH:MM bounds tighten a day to a minute (naive local, both ends inclusive, record truncated to the minute). Rows with no placeable time (`unmatched-`/`ambiguous-` sentinels) pass every range; the dossier's own date-windowed views still require explicit `data.date`.
- **Unknown-map records hidden by default** in the Matches dossier; the narrow panel exposes a toggle to surface them for one-off investigations. The Unknown tab always shows them.
- **Tesseract gate**: `tesseractReady` computed drives a System Alert banner + disables Parse/Watch when OCR engine missing.
- **Unknown Maps view**: records with no `data.map` surface via `unknownRecords` computed.
- **Per-card expand/preview state** in plain objects, reassigned on toggle for reactivity. `screenshotURL(filename)` → `/_screenshot/<encoded>` served by `ScreenshotHandler()`.
- **Event subscription**: `useServerEvents` subscribes on mount and unsubscribes on unmount; `parse-progress` and `run-finished` go to the parse store's run machine (`composables/ingest/parseRunMachine.ts`), whose run end reloads the matches.

## Tests

SFC-level tests use **Testing Library** (`@testing-library/vue` + jest-dom +
user-event) — `@vue/test-utils` is banned in `src/**/*.test.ts` (eslint
`no-restricted-imports`; it survives only as a transitive dep of
`@testing-library/vue`). Query ladder: `getByRole(name)` > `getByLabelText` >
`getByText` > a justified `querySelector` escape hatch annotated with
`eslint-disable-next-line testing-library/no-node-access -- <reason>`.

**What you may NOT assert** (`no-restricted-syntax`, error): `toHaveClass`,
`toHaveStyle`, a `.style` / `.className` / `.classList` read inside `expect()`,
and `toHaveAttribute` / `getAttribute` on a `data-*` name. Setup-time writes
(`el.style.width = …` in a fixture) stay legal — the rules are scoped to
`expect()`. The escape is an annotated
`// eslint-disable-next-line no-restricted-syntax -- <reason>`; the sanctioned
reasons are aria-hidden decoration, a visual tint encoding a threshold
(`bucketCellClass`, `row.judgment`, diff row tints), a `data-*` the app itself
reads back (`data-widget-id` → drag engine, `data-combo-id` → click-outside),
and focus/source-order pins no TL query expresses.

**Meters carry their value in ARIA.** A share/winrate/progress bar puts
`role="progressbar"` + `aria-valuenow` (+ `aria-valuemin`/`max`, or
`aria-valuetext` for non-percent units) on the **fill** element, never on the
`.bd-bar` track — a progressbar makes its children presentational, and the
track holds visible text (`.bd-time`) that must stay in the a11y tree. The
accessible name is identity-only (`` `${row.key} winrate` ``) — with one
deliberate exception: a bar whose TINT passes judgment appends that
judgment to its name (`` `Wed share — winning` ``), because a verdict
carried by color alone is no verdict at all for a screen-reader or
colorblind player (WCAG 1.4.1). The vocabulary is a single lookup,
`JUDGMENT_LABEL` in `@/match/trends/match-heatmap-helpers`, keyed by the same
band the class is — so a band cannot gain a color without gaining a
word. The rule is scoped to surfaces where the tint is the ONLY cue: a
heatmap cell is a bare colored button, so it speaks its band, while the
hero-pool and Elo-picker rows print `11x · 64%` in text beside the bar
and are left alone (a redundant encoding is not a 1.4.1 failure). The
number still lives in `aria-valuenow`, so tests read
`getByRole('progressbar', { name: 'ana winrate' })` and assert the attribute.
An indeterminate bar omits `aria-valuenow` rather than lying with 0. App-level
tests use `renderApp(overrides?)` from `@/test-utils` (installs an api mock via
`setApiBacking()` on the `@/api-client` seam, so the Wails/fetch shim never
fires): `await renderApp({ records: [...] })` then assert via `screen`. The
barrel also exports `fireBackendEvent(name, data?)` for driving captured
`EventsOn` handlers (simulating `run-finished` / `parse-progress`) — pair with
`await flushPromises()` (also from `@/test-utils`) for async handlers — plus
`renderWidget` for dashboard widgets (fragment roots: query via `screen`, not
`container`). Import TL query APIs from `@testing-library/vue` (one dom
instance) and always import the harness from the `@/test-utils` BARREL — the
eslint plugin's `utils-module: '@/test-utils'` detection keys on that exact
specifier. Known happy-dom gotcha: user-event's awaited chains can silently
drop dispatches on store-backed views whose vue-query notify re-renders between
queued events — fall back to TL `fireEvent` there (equivalent to VTU's old
`trigger()`).

**Query-cache test hygiene.** The QueryClient is reached ONLY through
`getQueryClient()` — never a module-level `const` — because it lives in a
`globalThis` slot: a test file running `vi.resetModules()` would otherwise
end up with two clients, one held by the freshly-imported components and
another by whatever imported the module earlier (that split silently broke
a test's cache clear once). `vitest.setup.ts` installs a FRESH client
before each test via `resetQueryClient()` (dynamically imported at
teardown — a static import there would drag the app module graph, and with
it a real `@/api`, into every file before its own `vi.mock` could apply)
and `afterEach(cleanup)` tears down Testing Library renders (test.globals is
off, so TL's auto-cleanup never self-registers — the explicit hook is
mandatory). Two rules when a test touches
server state: (1) **seed the cache BEFORE the store exists** —
`seedQuery(qk.x, data)` (from `@/test-utils/queryTestUtils`) ahead of the
first `useXStore()` call means the observer sees fresh data and never
fires the initial fetch that would clobber the seed when its mock
resolves; (2) query results land after the notifyManager's scheduling —
await a macrotask (`await new Promise(r => setTimeout(r, 0))`), not just
`flushPromises()`, before asserting on freshly-fetched state.

**Two runners with disjoint file patterns.** Vitest → `src/**/*.test.ts` (unit + composable + SFC via Testing Library `render()`). Playwright → `frontend/tests/e2e/**/*.spec.ts` (real browser + axe-core a11y). Vitest's default discovery (`**/*.{test,spec}.ts`) WILL sweep in Playwright specs unless the include glob is pinned — loading one under Vitest crashes with `Playwright Test did not expect test.describe()`. Adding a new runner: pick an extension/dir the others don't claim AND update `vitest.config.ts` `test.include`.

**Playwright e2e.** Specs in `frontend/tests/e2e/<feature>/` — one folder per feature area (`matches`, `match`, `dossier`, `data-table`, `narrow`, `trends`, `unknown`, `coach`, `elo`, `dashboard`, `onboarding`, `update`, `parse`, `settings`, `a11y`, `app`); pick the one whose surface the spec drives. The `tests/e2e/` ROOT holds only the shared harness: the `_*.ts` helpers (import them as `'../_fixtures'`) and the `coverage-*.ts` files `playwright.config.ts` names by path. The two `*-snapshots/` directories also stay at the root and are found by BASENAME (`snapshotPathTemplate` is `{testDir}/{testFileName}-snapshots/`), so two specs must never share a basename across folders. `task test-e2e` builds the frontend + `serveronly` binary into `/tmp/recall-e2e/`, serves on `:7099` with `HOME=/tmp/recall-e2e`. Mock backend with `page.route('**/api/...', route => route.fulfill({status, contentType, body: JSON.stringify(...)}))` — the server stays running across tests, so route mocks are the only way to drive feature-specific fixtures. Start here: `app/smoke.spec.ts` (loads, tab nav, skip-link), `a11y/a11y.spec.ts` (axe per view). Every user-visible affordance starts with a failing spec here BEFORE implementation — see *UI features need a failing e2e first* below, which is the canonical statement of that rule.

**No SFC ships without a unit test. Ever.** A new `.vue` file gets a
sibling `*.test.ts` in the same commit — not "later", not "the e2e covers
it". An e2e proves the transport chain through ONE path; the render
branches beside that path are exactly what it does not touch, and they are
where a component says the honest thing instead of the confident one (no
rate when nothing was decided, "no readings" instead of printed zeros, a
disabled control naming its reason). Those branches are invisible to a
green e2e and to a green coverage percentage, because a file nothing
imports contributes no uncovered lines to a suite that never loads it.

This is written down because it happened: thirteen Elo-tab components and
`ViewLoadError` shipped at 0% — 280 uncovered branches — and the gap only
surfaced when a coverage floor bit a later PR that had nothing to do with
them. The bill for an untested component is paid by whoever touches the
file next.

The same rule reads forward: if you are ABOUT to add a `.vue` file, the
test file is part of the change, and `task cover-frontend` naming your new
component at 0% is a failed change, not a follow-up ticket.

**UI features need a failing Playwright e2e first.** Any feature that adds or
changes a user-visible affordance (button, filter, card state, modal, view)
starts with a RED `frontend/tests/e2e/<feature>/*.spec.ts` — the specs live in
feature folders, helpers stay at the `tests/e2e/` root — driving it through a
real browser via `page.route()` mocks. Unit tests cover render branches and
composable contracts, but only the e2e proves the full transport chain
(api.ts ↔ /api/* ↔ Go handler ↔ Store ↔ aggregator ↔ Vue render). "Stitching a
known pattern across layers" is NOT an exemption — the match-deletion feature
shipped with a latent `r.json()`-on-204 bug because no e2e exercised the
POST → reload round-trip.

**The e2e locator ladder is NOT the unit ban list.** Native queries come first
and `playwright/prefer-native-locators` enforces it: `locator('[role=tab]')`,
`locator('[data-testid=x]')`, `locator('[aria-label=…]')` and the
title/placeholder/alt forms are errors, because each spells an already-accessible
query as CSS. Below that tier, `data-*` and class-state pins are **sanctioned** —
the built page is the public surface here, and a compact hook beats a brittle
text match on rows/chips/panels with no accessible handle. Tabs and panels are
queried by role; the two whose accessible name grows a suffix use an anchored
regex (`getByRole('tab', { name: /^Matches/ })` — the filters dot; `/^Unknown/` —
the badge count). Named exemptions from the rule, deliberately structural:
`elo/elo-scenarios.spec.ts` (its 21-attribute sweep — the attribute NAMES are the
snapshot schema) and `a11y/a11y-theme-snapshot.spec.ts` (`[class*=…]` family probes).
Route-callback captures go through `routeCapture<T>()` in `tests/e2e/_capture.ts`,
and nullable reads through its `must()` — the specs are type-checked by
`tsconfig.e2e.json` (`npm run typecheck:e2e`), so `as`-casting past a null is a
build failure, not a habit.

**Local iteration loop.** `reuseExistingServer: !process.env.CI` keeps
`recall-server` running across `npx playwright test` runs, but the binary embeds
`frontend/dist` at build time. After any `frontend/src/**` or `pkg/**` change,
rebuild + kill before retesting:
`cd frontend && npm run build && cd .. && go build -tags serveronly -o /tmp/recall-e2e/recall-server . && lsof -i :7099 | awk 'NR==2 {print $2}' | xargs -r kill`.
Symptom of a stale server: locator counts stay at pre-change values for ~14
polling retries despite correct `page.route()` mocks. `task test-e2e` rebuilds
for you.

## Vue & TypeScript smells

A smell is a *hint* to look closer, not a defect to reflexively refactor — weigh
it against YAGNI and the rule of three first. The cross-cutting catalog (bloaters,
couplers, dispensables) is in the root `CLAUDE.md`; these are the ones specific to
this half of the codebase. A parenthetical marks which linter catches it
(**lint**); the rest are review-time judgment.

**Vue-specific:**

- *`watch`/`watchEffect` as derived state* — writing a ref a `computed`
  could express declaratively → derive during render; an effect is for real
  external side effects.
- *Side effects in a `computed`* — a getter that writes state, fires
  requests, or touches the DOM → move the effect out; getters stay pure.
- *Shadow state* — copying a prop/store value into a local `ref` "for
  editing" with no explicit sync contract → `computed` get/set or an
  explicit draft+commit.
- *Prop mutation* — assigning to a prop or mutating a prop-passed object
  (**lint** vue/no-mutating-props). Data flows down; store actions flow up.
- *Giant SFC* — markup + business logic + styles past ~500 lines → pure
  logic to `@/match/`, stateful logic to a composable, style bulk to a
  scoped sibling stylesheet (`<style scoped src="./x.css">` keeps hash
  scoping and chunk placement).
- *Fetch outside the query layer* — a component or watcher fetching server
  state directly → `src/queries/` owns server state (see
  `frontend/CLAUDE.md`).
- *Prop drilling / emit relay chains* — threading values through layers that
  don't read them → components read the Pinia stores directly (this repo's
  documented inversion of the generic advice).
- *Un-`markRaw`'d composable bundle on a store* — Pinia's `reactive()`
  deep-unwraps the bundle's inner refs and silently breaks them
  (load-bearing gotcha in `frontend/CLAUDE.md`).
- *`v-if` with `v-for` on one node* (**lint** vue flat/recommended);
  *array index as `:key`* on reorderable lists — review-caught: the
  preset only checks that a `:key` exists, and an index satisfies it.
- *Manual DOM access* — `document.querySelector` in a component → template
  refs (destructured to top-level consts — dotted `ref="obj.prop"` silently
  registers nothing).

**TypeScript-specific:**

- `any` → a real type, or `unknown` narrowed at the boundary (**lint**
  `no-explicit-any`).
- *Assertion over narrowing* — `x as T` / non-null `x!` to silence the
  checker → a type guard or an honest check (`noUncheckedIndexedAccess`
  index access in numeric kernels is the accepted exception).
- `enum` → a union of string literals, which needs no runtime shape.
- *Over-wide boundary type* — forcing callers to satisfy fields you never
  read → narrow with `Pick<>` or a permissive local interface (*see
  TypeScript / Vue*).

## Gotchas

- **Match time: display from the canonical UTC instant, not the naive OCR
  fields.** `data.date`/`data.finished_at` are the OW scoreboard's naive local
  wall clock (no timezone); `data.played_at_utc` is the backend-derived canonical
  UTC (RFC3339). Human-display helpers (`fmtTime`, `formatRowDate`,
  `formatFinishedAt`) prefer `matchInstantUTC(rec)` rendered in the viewer's
  current zone (`formatLocalFromUTC`, sharing `formatParsedAt`'s convention) and
  fall back to the naive strings for rows without the column (backfilled by
  Re-parse All). For a stationary viewer the output is identical to the naive
  render. The SORT/compare key (`matchTime`) is intentionally still the naive
  string — don't "fix" it to UTC without checking #607's date-range predicate and
  the heatmap/grouping helpers, which compare against it.

- **Run from `frontend/`.** `npx vitest` / `npx playwright test` /
  `npm run *` need the cwd to be `frontend/`. Vitest errors with a
  misleading "Install @vitejs/plugin-vue to handle .vue files";
  Playwright errors with "two versions of @playwright/test" / "No
  tests found" because it resolves its config relative to cwd and
  the sibling `node_modules` at the repo root confuses resolution.
  Use `cd frontend && …` or `npm --prefix frontend run …`. The
  `task` targets (`task test-frontend`, `task test-e2e`, `task
  cover-frontend`) handle cwd automatically.

- **Vue 3 ref auto-unwrapping.** In `<script setup>`, refs are
  auto-unwrapped at the template top level — `myRef` in a template
  already equals `myRef.value`. Writing `myRef.value[key]` in a
  template therefore double-unwraps and returns `undefined` silently.
  Always access `.value` inside a wrapper function in TypeScript and
  call the function from the template.

- **Refs inside a prop-passed object don't auto-unwrap.** Templates
  auto-unwrap top-level refs but stop at object depth. When bundling
  a composable's return as a single prop (`CardStateApi`,
  `FiltersApi` pattern), consumers must use `.value` on the inner
  refs: `cardState.previewOpen.value[filename]`, not
  `cardState.previewOpen[filename]`. TypeScript prop types should
  declare these as `Ref<X>` so the type-check catches misuse.

- **`null` doesn't drop a Vue attribute.** The type-check rejects `null` for boolean/Booleanish attrs (`:inert`, `:aria-hidden`, `:aria-pressed`). Use `undefined`: `:inert="cond || undefined"`, `:aria-hidden="cond ? 'true' : undefined"`.

- **`loading="lazy"` breaks `v-if`-inserted images.** Browsers assign zero viewport presence to `<img>` added by `v-if`, so IntersectionObserver never fetches. Images appearing on user action must omit `loading="lazy"` (or use `eager`).

- **Use `:where()` for UA-default resets.** Promoting `<span class="badge">` → `<button class="badge">` brings back UA `appearance`/`background`/`border`/`padding`/`font` defaults. Wrap overrides in `:where(button.badge, ...) { appearance: none; ... }` so specificity stays 0 and existing `.badge` rules win.

- **A clickable container with interactive chips cannot be `role="button"`.** Nesting interactive elements is invalid HTML/ARIA and the outer role strips keyboard reach from the chips. When the row needs both an outer click handler AND inner chips, leave the container as a plain `<div>` (or `<li>` for list rows) with `@click` but no role/tabindex, and give the keyboard affordance a dedicated `<button>` inside. Canonical in the new `.leaf-row` (no outer role; click opens the detail panel).

- **happy-dom `document.activeElement` fails `.toBe(wrapper.find(...).element)`** despite identical serialization. Compare via `.id` or another attribute, not element identity.

- **Lefthook's frontend hooks (eslint/stylelint) routinely skip "no files for inspection"** even with files staged. Run `cd frontend && npm run lint:js` (`eslint .` — the WHOLE tree: src, tests, e2e specs, config files, `.cjs` scripts; only generated artifacts in `eslint.config.js`'s `ignores` are exempt) + `npx stylelint 'src/**/*.{vue,css}'` manually. `task lint` + CI catch it; only the local hook is unreliable.

- **`stylelint-config-standard` rejects BEM `--`.** `selector-class-pattern` only allows kebab-case (`.foo-modifier`, not `.foo--modifier`). Also requires empty line before every rule block (including `:hover` after `}`). Errors not warnings — most are autofixable via `npx stylelint --fix`.

- **knip project scope is `src/**/*.{ts,vue}`.** No `ignoreDependencies` needed: knip ≥6.23 resolves typescript-eslint's internal `@eslint/js` use (the old ignore entry now trips a "remove from ignoreDependencies" hint), and `@vitest/coverage-v8` is detected via `coverage.provider: 'v8'`. Run via `task dead-code-ts`.

- **The TypeScript split: TS 7.1 type-checks, TS 6 lints and generates.**
  `npm run typecheck` runs `typescript` 7.1 from the nested package
  `frontend/typecheck/`, whose `tsconfig.json` extends this folder's and adds
  `contentMappers: [{ "package": "@vue/content-mapper" }]` — the Vue language
  tools v4 alpha, which replaced `vue-tsc` (it patched TS 6's JS compiler,
  which TS 7 does not have). Its `pretypecheck` script installs that folder
  from its own lockfile, so `npm run typecheck` is still the one command.
  It is a separate package, not an alias here, for two reasons that were
  tried first: the mapper finds its TypeScript by resolving `typescript/ast`
  from the tsconfig's own folder, so with this folder's `typescript` at 6 it
  never loads 7.1; and npm rejects the mapper's `typescript >=7.1` peer
  against the root 6 (an `overrides` entry cannot satisfy a peer).
  This folder keeps `typescript` `~6.0.x` (TILDE — a caret would drift past
  6.1) for three consumers that cannot run on 7 yet: typescript-eslint
  (peer `>=4.8.4 <6.1.0` on every `@typescript-eslint/*` package; its
  `tsgo` backend is still experimental), `@hey-api/openapi-ts` (TS 6's
  JS API), and `typecheck:e2e`. **Revisit when typescript-eslint publishes a
  `typescript` peer admitting 7** (check with `npm view typescript-eslint
  peerDependencies`, don't assume). `typecheck/`'s two packages are EXACT,
  bumped by hand TOGETHER — the mapper is alpha and tracks TS minors — and
  Dependabot has no entry for the folder on purpose; after a bump, plant a
  type error in a `.vue` file and confirm the type-check catches it (a
  mapper that silently stops loading leaves every SFC unchecked and the
  run green). TS 6 note: `baseUrl` is deprecated — `paths` resolve relative
  to the tsconfig, don't reintroduce it. `@hey-api/openapi-ts` stays
  EXACT-pinned (it ships hundreds of 0.x versions — pick a new one
  deliberately, ≥7 days old per the `.npmrc` cooldown, and regenerate +
  diff `src/client`).

- **Bundle-size budget.** The KB thresholds live in
  `scripts/ci/check-bundle-size.sh` (run by the `ci.yml` "Enforce bundle-size
  budget" step) — that script is the single source of truth; read the numbers
  there, don't restate them here (they've already drifted between docs once).
  JS is budgeted twice: our code, and third-party code, which `vite.config.ts`
  emits as `vendor-*` chunks by library family so a dependency bump can't trip
  the tight app budget. A new runtime dependency lands in the app chunks (and
  the app budget) until a `codeSplitting` group names it.
  Lazy-load via `defineAsyncComponent(() => import(...))` in App.vue so only the
  router-shell counts toward initial budget — applies to the four view components
  (Matches, Ingest, Settings, Unknown) AND to any substantial modal surface
  (currently MatchDetailPanel, MatchScreenshotLightbox, KeyboardShortcutsModal).
  `App.lazy-views.test.ts` guards against regression to static `import` for every
  entry; a new modal needs to be added there too.

- **Nested modals: inner Esc needs CAPTURE phase + `stopImmediatePropagation`.** `useModalFocusTrap` registers Esc on `document` at bubble phase; a second modal stacked over the first (lightbox over detail panel, cheatsheet over either) can't prevent the outer trap from also firing by adding another bubble-phase listener — both run on the same target. Use `document.addEventListener('keydown', …, true)` (capture) and call `e.stopImmediatePropagation()` so the outer trap's bubble Esc never sees the event. Pattern in `MatchScreenshotLightbox.vue` + `KeyboardShortcutsModal.vue`. Same logic for the outer modal needing to suppress global shortcuts: `useKeyboardShortcuts` also installs its dispatcher at capture phase, registered at App mount before any per-modal listener — so the composable accepts a `suppressed: Ref<boolean>` opt-out (App.vue passes `openCheatsheet`).

- **Playwright `.click()` on a parent with `@click.stop` children.** The default `.click()` lands on the element's geometric center. If the center falls on a child that calls `e.stopPropagation()` (slot chips inside `.sources-toggle`, removable filter chips inside `.mf-trigger`, etc.), the parent's click handler never fires and the test waits-then-fails on state that won't change. Click a stable text-only child instead — e.g. `.sources-toggle .sources-label` — or pass `{ position: { x, y } }` to land on a known coordinate.

- **No network calls on mount unless the user asked.** The masthead update check used to fire `GET /api/v1/system/update` on every boot — replaced with a "Check for updates" button. New chrome that calls GitHub / external services should follow the same user-pulled pattern (button + Checking… state) rather than silently roundtripping at boot.

## A11y

Accessibility rules (axe/reduced-motion spec setup, WCAG-AA contrast math, and
the focus-trap / tablist / skip-link patterns to mirror) now live in
`.claude/rules/a11y.md`, which auto-loads when you touch components, styles,
`App.vue`, or test specs.
