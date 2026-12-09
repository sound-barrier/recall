# Bundle-size budget history

The four byte budgets in `scripts/ci/check-bundle-size.sh` get bumped
when real features need the room. This is the running record of why
each bump happened, so a future maintainer doesn't have to
`git blame` a single overgrown comment.

Append a row to the table when you bump a budget. Date in ISO 8601;
the **PR** column is whichever PR landed the bump; the **JS** /
**CSS** columns are the **total** budgets after the change (in
bytes — same units the script asserts against). One-line rationale,
no soft-pedaling. Numbers that go down get a row too.

| Date | PR | Init JS | Init CSS | Total JS | Total CSS | Rationale |
|---|---|---|---|---|---|---|
| 2026-07-28 | disruption-filters | 162000 | 76000 | 1528000 | 372000 | Leavers and throwers became per-side SETS, with a "With a thrower" narrow facet + clause, the shared multi-side `MatchDisruptionChooser` (mounted twice), the `match-disruption` row-stamp helper, `leaver:` / `thrower:` search fields, and the leaver-exit quick-add (split Add-match menu + `useAddMatchMenu` + the modal's stripped mode). Measured against main: total JS 1515289 -> 1521241, ~5.9KB, all in the lazy MatchesView chunk; initial JS 155158 -> 156057 and both CSS budgets untouched. New feature, not bloat absorption. Set to 1528000 so ~6.8KB of headroom remains — the note in the script asks for room rather than a razor-thin margin. |
| 2026-07-19 | design-system-consistency | 162000 | 76000 | 1520000 | 372000 | Design-token adoption: 646 font-size, 327 border-radius, 205 duration and 91 spacing declarations became `var(--token)` references. A token reference is ~11 bytes longer than the literal it replaces and the minifier can't fold it, so RAW CSS grows 4% (init 68277 -> 71330, total 347710 -> 362389). Gzipped — what users actually transfer — it is +234B init and +674B total (1.3%), because the token names repeat and compress. Bumping the raw caps to match a real 0.9KB-over-the-wire cost, not to absorb bloat. Set with ~3KB headroom so the next one-line change does not trip the gate. |
| 2026-07-10 | elo-verdict-dials | 162000 | 69000 | 1520000 | 355000 | Verdict + dials combined band: the measured-baseline projections, edited-state tracking, and the "Your edits, priced" delta strip put total JS 2.8KB over (1510000 -> 1520000). |
| 2026-07-10 | elo-receipts-playbook | 162000 | 69000 | 1510000 | 355000 | Elo receipts/playbook batch: hero-picker toggle rows + select-all toolbar styles tipped total CSS 451B over the ~600B headroom the elo-page-redesign row predicted would go next (350000 -> 355000). |
| 2026-07-10 | elo-page-redesign | 162000 | 69000 | 1510000 | 350000 | Elo page redesign: the playbook band (EloPlaybook + the ranked, meter-priced EloNextMoves card + elo-next-moves helper) and the pool-band hero-row restyle put total JS 2.7KB over (1500000 -> 1510000); total CSS squeaks under with ~600B headroom — the next CSS-adding elo change bumps it. |
| 2026-07-10 | elo-phase3 | 162000 | 69000 | 1500000 | 350000 | Elo phase 3: session-hygiene evidence, change-point scan + skill-chart markline, Bayesian lift table (elo-changepoint/elo-lift + EloLiftTable) — the lift-table styles tipped total CSS 404B over (345000 → 350000); total JS stays under its cap. |
| 2026-07-10 | elo-phase2 | 162000 | 69000 | 1500000 | 345000 | Elo phase 2: bootstrap season simulator (elo-simulate + sim band + chart fan) and Kalman skill curve (elo-kalman + skill band) — ~9KB in the lazy Elo chunk left <2.5KB headroom (total JS 1490000 → 1500000). |
| 2026-07-09 | elo-statistics | 162000 | 69000 | 1490000 | 345000 | Elo statistics layer: Beta-posterior verdict/credible interval/honest timeline (elo-bayes), measured decay slope + plateau preview, runs test + 2×2 tilt significance, win/loss stat drivers (elo-drivers), streak-depth + streak-meter evidence (elo-streaks) — ~3.5KB in the lazy Elo chunk (total JS 1475000 → 1490000, ~11KB headroom). |
| 2026-07-09 | - | 162000 | 69000 | 1465000 | 345000 | Elo Calculator scoped styles (form, cards, evidence grid), total CSS 335000 → 345000 (~5.5KB). |
| 2026-07-09 | - | 162000 | 69000 | 1465000 | 335000 | Elo Calculator tab lazy chunk (view + projection math + chart options), ~28KB (total JS 1430000 → 1465000). |
| 2026-07-08 | - | 162000 | 69000 | 1430000 | 335000 | Hero Pool band scoped styles (three-column layout, bars, gear), total CSS 332000 → 335000 (~1KB). |
| 2026-07-08 | - | 162000 | 69000 | 1430000 | 332000 | Hero-swap discipline: Heroes-per-match + Hero-pool widgets, helpers, Compare Heroes rows, ~1.3KB total-only. |
| 2026-07-08 | - | 162000 | 69000 | 1424000 | 332000 | Form-mode scoped styles (verdict card, preset chips, pairing controls, sparklines), total CSS 325000 → 332000 (~5KB). |
| 2026-07-08 | - | 162000 | 69000 | 1424000 | 325000 | Compare tab Form mode: FormCompareView + slices/verdict/drill-through in the lazy compare chunk, ~16KB total-only. |
| 2026-07-07 | - | 162000 | 69000 | 1402000 | 325000 | Season Comparison scoped styles (A/B/Δ table, scope toggle, controls), total CSS 322000 → 325000 (~2KB). |
| 2026-07-07 | - | 162000 | 69000 | 1402000 | 322000 | Season Comparison tab: SeasonCompareView lazy chunk + compare helpers/aggregate, ~13.5KB total-only (initial JS unchanged). |
| 2026-07-07 | - | 162000 | 69000 | 1385000 | 322000 | Competitive seasons: season-assignment helpers + pickedSeason clause/predicate + NarrowTimeScope selector + reference-data plumbing, ~2KB (total JS 1380000 → 1385000). |
| 2026-07-06 | - | 162000 | 69000 | 1380000 | 322000 | Breakdown-bar alignment grid in shared components.css (global by design; 12 widgets share it), initial CSS 68000 → 69000 (~0.5KB). |
| 2026-07-06 | - | 162000 | 68000 | 1380000 | 322000 | 2026-07 QoL batch scoped styles (toasts, pips, pinned section, backup row), total CSS 317000 → 322000 (~1.5KB). |
| 2026-07-06 | - | 162000 | 68000 | 1380000 | 317000 | 2026-07 QoL batch: pin toggle + markdown generator + tilt/session toasts + CI helpers + tour pips, ~12.7KB across lazy chunks (total JS 1365000 → 1380000). |
| 2026-07-06 | - | 162000 | 68000 | 1365000 | 317000 | Apply-previous-annotation journal affordance (~2KB in the lazy detail-panel chunk); prior total-JS headroom <1.5KB (1360000 → 1365000). |
| 2026-07-03 | - | 162000 | 68000 | 1360000 | 317000 | "Best times to play" heatmap card registers HeatmapChart + VisualMapComponent, ~37.5KB in the lazy TrendChart chunk (total JS 1320000 → 1360000). |
| 2026-07-03 | - | 162000 | 68000 | 1320000 | 317000 | echarts 6.1 major (CVE-2026-45249 fix), ~44KB in the lazy TrendChart chunk (total JS 1270000 → 1320000). |
| 2026-07-03 | - | 162000 | 68000 | 1270000 | 317000 | Phase-5 sample-size caveat chip (.bd-low-n), initial CSS +192B (67000 → 68000). |
| 2026-06-28 | wails-v3 | 162000 | 67000 | 1256000 | 317000 | feat(desktop)!: Wails v2→v3 migration. The frontend transport (api.ts) now imports `@wailsio/runtime` (Call.ByName / Events / Browser) — a module with import-time side effects (`window._wails = {}`), so it can't be tree-shaken out of server-mode bundles. ~+16.7 KB total JS (1252764 over the prior 1236000 cap); initial JS flat at 127375 (it lands in shared chunks, not the eager masthead shell); CSS unchanged. Bumped total JS to 1256000. |
| 2026-06-27 | app-menu | 162000 | 67000 | 1236000 | 317000 | feat: Chrome/Firefox-style application menu — native macOS menu bar (About / Settings / View / Help wired to the in-app dialogs) + a ⋮ kebab on Windows/Linux/browser, plus an About dialog (identity + update hub, absorbing the old "Check for updates" button) and a Settings dialog mirroring the tab (shared `SettingsSections`). The kebab (`AppMenuButton`) + its scoped dropdown styles ride the eager masthead chunk: initial CSS 65726 over the prior 64000 cap (~+1.7 KB). The two lazy dialogs + `useAppMenu`/`useNativeMenu`/`app-links` net ~+2.9 KB total JS (1232943) and ~+3.2 KB total CSS (314254) over the deleted UpdateCheckModal. Bumped initial CSS to 67000, total JS to 1236000, total CSS to 317000. |
| 2026-06-21 | filter-followups | 162000 | 64000 | 1219000 | 306000 | follow-up polish on the value-filter PR: cell-range-select auto-scroll near the pane edges (useCellSelection drag loop + elementFromPoint re-resolve), a clickable result-strip filter in the leaf rows, the funnel cue on the data-table filter cells, and the active-result highlight. ~+450 B total JS (1217448 over the prior 1217000 cap), all in the lazy MatchesView chunk; CSS under cap. Bumped total JS to 1219000. |
| 2026-06-21 | data-table-cell-copy | 162000 | 64000 | 1217000 | 306000 | feat(matches): cell range-select + copy (TSV) for the data table — `useCellSelection` (drag a rectangle, click-vs-drag disambiguation), `match-table-tsv` (`cellText` per column + `buildSelectionTsv`), per-cell `data-col` + highlight, and a Ctrl/Cmd+C clipboard handler. ~+1.7 KB total JS (1215177 over the prior 1215000 cap), all in the lazy MatchesView chunk; CSS under cap. Bumped total JS to 1217000 — the final data-table spreadsheet feature. |
| 2026-06-21 | role-pivot | 162000 | 64000 | 1215000 | 306000 | feat(matches): pivot the leaf list + data table by role (per-role chips, mirroring the hero pivot). New `rolePlays`/`rolePercent` helpers + the role pivot threaded through `useTableSort` (a Role sort level) and `useMatchesGroup` (per-section float), the `heroRole` map plumbed into both, and per-role chips in MatchLeafRow + MatchTableRow. ~+2 KB total JS (1211466 over the prior 1210000 cap), all in the lazy MatchesView chunk; CSS under cap. Bumped total JS to 1215000 with headroom for the cell-range-copy follow-up still landing in this PR. |
| 2026-06-21 | data-table-spreadsheet | 162000 | 64000 | 1210000 | 306000 | feat(matches): make the data-density table spreadsheet-like — per-hero pivot-sort chips + click-a-cell-to-filter (Map/Result), with column-resize / frozen leading columns / cell-range-copy still landing in this same PR. The new per-cell chip + filter-button + pivot scoped styles add ~600 B total CSS (300550 over the prior 300000 cap); INITIAL budgets + total JS unchanged. Bumped total CSS to 306000 with headroom for the resize/freeze/selection styles still to come in the feature set. |
| 2026-06-20 | grid-selection | 162000 | 64000 | 1210000 | 300000 | feat: the interactive grid-selection feature set across all three dossier widgets. Geography gains a DOM-agnostic spreadsheet selection engine (`useMapRoleSelection` — cell/row/column/drag-box, Ctrl/Shift Excel modifiers, a maps×roles facet model, keyboard grid) + a combined-stats readout; Campaign Log gains Shift+click range-extend, month-pick, and a matching readout; Hero×GameMode gains an Excel-hybrid select (plain drills, Ctrl/Shift selects) + readout. Plus header Reset buttons + click/drag-empty reset + reserved no-shift readout slots on all three. Net ~+3.8 KB total JS (1203796 over the prior 1200000 cap), all in the lazy MatchesView chunk; INITIAL JS flat at 122149, CSS under cap. Bumped total JS to 1210000 (~0.5% headroom). |
| 2026-06-18 | trends-brush-click-zoom | 162000 | 64000 | 1200000 | 300000 | feat(matches): make the Trends charts interactive (brush a range → narrow the set, click a point → open the match, bottom zoom/pan slider). Registers three more tree-shaken ECharts pieces in the lazy TrendChart chunk — BarChart (for the upcoming rank-delta chart), DataZoomComponent (the slider), BrushComponent (the always-on lineX brush). ~+86 KB on the TOTAL (1076189 → 1165849 measured), all in the lazily-loaded chunk; INITIAL JS flat at 107155 (far under the 162000 cap). Bumped total JS to 1200000. |
| 2026-06-17 | in-app-trend-charts | 162000 | 64000 | 1120000 | 300000 | feat(matches): in-app ECharts time-series "Trends" section. Four line charts over the narrowed set (SR by hero, selectable per-match stat, rolling win-rate, per-10 perf) fed by pure series builders (`match-trends-helpers`) → `useMatchesTrends` dossier series → option builders → a themed/a11y/reduced-motion `<TrendChart>` wrapping vue-echarts. ECharts is tree-shaken (line chart + grid/tooltip/legend/markline + canvas renderer only, no barrel) and lands in its OWN lazily-loaded chunk (`TrendChart-*.js`, ~503KB raw) that only downloads when the user expands the collapsed-by-default Trends section. INITIAL JS is therefore unchanged (107298, far under the 162000 cap) and total CSS barely moves (the section's styles are ~1.5KB scoped). The jump is entirely the ECharts engine on the TOTAL: 575000 → 1076189 measured. Bumped total JS to 1120000 (~4% headroom). This is the deliberate cost of the user's ECharts choice; uPlot would have been ~40KB but ECharts won the call. |
| 2026-06-15 | match-data-pivot-csv | 162000 | 64000 | 575000 | 300000 | feat(matches): drag-and-drop pivot view + flat one-row-per-match CSV export + split mode/queue & E/A/D table columns. New pure pivot engine (`pivot-fields` catalog, `pivot-aggregate` crosstab folder, `useMatchPivot` persisted config) + 4 builder SFCs (`PivotTable`/`PivotShelf`/`PivotFieldChip`/`PivotCrosstab`) with native HTML5 DnD + keyboard menus + a win-rate heat-map, the `useTableMode` Flat/Pivot toggle, and the `match-csv` RFC-4180 helper + export wiring. All in the lazy MatchesView chunk; initial budgets flat (104520 JS / 63680 CSS, both under cap). Net total JS 557837 over the prior 540000 cap (~+18 KB — the pivot engine + 4 SFCs + DnD/menu logic); total CSS 289188 over 282000 (~+7 KB scoped pivot styles). Bumped total JS to 575000, total CSS to 300000 with headroom for the e2e-only follow-ups. |
| 2026-06-15 | editable-manual-matches | 162000 | 64000 | 540000 | 282000 | feat: editable match data + manual match entry — two features on one per-match_key user-override layer. Adds `ManualMatchModal` (lazy chunk) + `useManualMatchForm` + `EditableStat` + the `match-overrides` helpers + the OCR/Edited/Manual provenance badge + inline-edit wiring across the detail panel. Net ~+16 KB total JS (527928 over the prior 512000 cap) — modal/form/edit logic, in the lazy MatchesView + manual-modal chunks; initial JS flat at 103689 (under the 162000 cap). Total CSS +~3.2 KB (277211 over 274000) from the modal + badge + editable-cell scoped styles. Bumped total JS to 540000, total CSS to 282000. |
| 2026-06-14 | data-table-multi-sort | 162000 | 64000 | 512000 | 274000 | feat(matches): multi-column ("Excel-style") sort for the Data-density table. `useTableSort` gains an ordered `SortLevel[]` stack (persisted via `usePersistedRef`) + a multi-key `compareMulti` fold + the `cycleSort`/`addLevel`/`removeLevel`/`moveLevel`/`setLevelDir`/`clearSort` mutators; `MatchesTable` grows Shift+click headers + numbered level badges. Net ~+283 B total JS (506283 over the prior 506000 cap), all in the lazy MatchesView chunk; initial JS flat at 101370. Bumped total JS to 512000 with headroom for the follow-up Custom Sort dialog PR. |
| 2026-06-13 | sfc-dense-views | 162000 | 64000 | 506000 | 274000 | refactor(sfc): Q2 — decomposing the dense view SFCs under 600 (MatchHeroModeBand → drill-nav + heatmap + matches SFCs; MatchesMembersList → MatchesTable; the remaining MatchesView / NarrowPopover / UnknownMapsView to follow). Each child SFC is a new module + its event-forwarding wiring; ~+1 KB total JS per view (502789 over the 502000 cap after MatchesTable), all in the lazy MatchesView chunk; initial JS flat at 101325. Bumped total JS to 506000 with headroom for the three remaining view decompositions. |
| 2026-06-13 | sfc-medium-trims | 162000 | 64000 | 502000 | 274000 | refactor(sfc): Q2 — trim the medium SFCs under 600 (MatchDetailPanel→useSmoothScroll, ProfileSwitcher→useProfileSwitcher, SettingsAdvanced→SupportedSourcesRow). Each extracted composable/child is a new module + (for the masthead-eager ProfileSwitcher) a small initial-chunk bump to 101325 (still far under the 162000 init cap); total JS +1 KB to 500104 over the 500000 cap. Bumped total JS to 502000. |
| 2026-06-13 | sfc-card-sections | 162000 | 64000 | 500000 | 274000 | refactor(sfc): Q2 MatchCardExpanded decomposition (part 2 of the markup/CSS-heavy split). Extracting the journal / status-choosers / heroes / rank / sources sections into child SFCs moves their scoped CSS out (total CSS flat — it just relocates between scoped blocks) but each child is a new module with props/emits + the parent's event-forwarding handlers, which Vite can't fold away: ~+1 KB total JS per pair of extractions (498495 over the prior 498000 cap), all in the lazy detail-panel chunk; initial JS flat at 100538. Bumped total JS to 500000 with headroom for the remaining card section (leaver) + the sibling oversized-SFC PRs. The card itself dropped 2858 → 612 lines across the part-2 PRs. |
| 2026-06-13 | sfc-splits | 162000 | 64000 | 498000 | 274000 | refactor(sfc): Q2 SRP first PR. Extract MatchCardExpanded's annotation editor into `useMatchAnnotationEditor` + the rule-of-three `useWindowMonths` (the follow-up the `hero-mode-row` row below explicitly flagged). A composable's public return-object keys can't be minified the way a component's inline `<script setup>` locals are, so the extraction costs ~178 B total JS (496178 over the prior 496000 cap), all in the lazy MatchesView / detail chunks; initial JS flat at 100538 (well under 162000). Bumped total JS to 498000 with a little headroom for the sibling markup/CSS-heavy SFC PR's sub-component extractions. |
| 2026-06-12 | hero-mode-drilldown | 162000 | 64000 | 496000 | 274000 | feat(matches): drill-down navigation stack for the Hero × Game-Mode band. Clicking a cell now narrows the page AND pushes a band-local stack (Hero×Mode → that mode's maps → that map's recent matches); a "Go back" button pops one level, reverting only the picks the band applied; a reconciliation watcher keeps the stack honest if filters are cleared from the rail. Adds two thin dossier aggregates (`mapCounts`, `recentMatches` + windowMonths) + the breadcrumb / maps-tile / recent-list render modes. Net ~+3.5 KB total JS (493561 over the prior 490000 cap), all in the lazy MatchesView chunk; CSS under cap. Bumped total JS to 496000. |
| 2026-06-12 | hero-mode-row | 162000 | 64000 | 490000 | 274000 | feat(matches): promote the Hero × Game-Mode heatmap from an opt-in grid widget to a full-width dossier ROW (sibling of Campaign Log / Geography). New `MatchHeroModeBand.vue` (migrated heatmap + a 1M/3M/6M/12M trailing-window picker feeding a new `windowMonths` param on the `heroGameModeCounts` dossier helper + an inline gear reusing `WidgetConfigPopover`); registered in `useSectionLayout`, removed from the widget registry. Net ~+1.8 KB total JS (488306 over the prior 488000 cap) — the new window-picker + gear + larger band template, all in the lazy MatchesView chunk. CSS up ~2.9 KB but well under cap; initial budgets unchanged. Bumped total JS to 490000. (Window-picker `loadWindow`/`pickWindow` now duplicated across Campaign Log + Geography + this band — a rule-of-three `useWindowMonths` extraction is the natural follow-up.) |
| 2026-06-12 | teammate-analysis | 162000 | 64000 | 488000 | 274000 | feat: teammate (member) analysis — a new narrow filter dimension (clone of tags, AND/stack semantics: pickedMembers + matchesMembers + chip-cloud picker) plus an opt-in win-rate-by-teammate dossier widget (`withWhomBreakdown` aggregate + WithWhomWidget). All in the lazy MatchesView chunk. Net ~+3.6 KB total JS (484869 over the prior 484000 cap). Bumped total JS to 488000; other budgets unchanged. Closes REVIEW.md D1 — the feature aggregates in memory, so no member DB index is needed. |
| 2026-06-11 | split-matchesview | 162000 | 64000 | 484000 | 274000 | refactor(matches): split MatchesView.vue into SFCs (REVIEW.md D2). Extracting MatchesArchiveDrawer globalized the contextual multi-select checkbox CSS (the combined `.leaf-checkbox, .archive-checkbox` selectors — shared by the live leaf row + the archive row) into app.css per the >1-component rule: +376 B initial CSS (63376 over the prior 63000 cap). The split otherwise SHRINKS the lazy MatchesView chunk substantially as its ~1.4 K-line scoped block redistributes to per-SFC chunks. Bumped initial CSS to 64000. |
| 2026-06-11 | geography-gear-filter | 162000 | 63000 | 484000 | 274000 | feat(matches): gear/display filter for the Geography (Map × Role) band. New `useMapRoleConfig` (persisted roles/mapTypes/maps sets, empty=all) + `MapRoleConfigPopover` (role + map-type pills, map search/checklist, Reset) + band wiring (client-side row/column filtering, empty state). All in the lazy MatchesView chunk. Net ~+5.4 KB total JS (483377 over the prior 478000 cap) + ~+5.6 KB total CSS (still under the 274000 cap). Bumped total JS to 484000; initial unchanged. |
| 2026-06-10 | modal-scroll-lock | 162000 | 63000 | 478000 | 274000 | fix(matches): freeze background scroll under every overlay (no jump). New `useScrollLock` (ref-counted overflow lock + non-passive wheel-block that cancels background scroll so WKWebView can't queue a pending scroll that snaps on close) baked into `useModalFocusTrap` + direct calls on the five non-trap overlays + the onboarding tour. Net ~+1.2 KB total JS (477225 over the prior 476000 cap). Bumped total JS to 478000. Total CSS unchanged; initial unaffected (the composable rides the shared trap that's already in the eager App.vue path). |
| 2026-06-10 | dossier-no-edit-mode | 162000 | 63000 | 476000 | 274000 | refactor(matches): remove dashboard edit mode. Deleted DashboardCustomizer/EditBanner/AddTile (modal + banner + tile) and added DossierManageMenu (compact Add dropdown) + DossierSection (inline section chrome) + useSectionLayout. Total CSS DROPPED ~8.7 KB (262477, the deleted modal/banner styles outweigh the new ones); total JS net ~+1 KB. Initial JS rose ~290 B over the 161000 cap (161290) — a Vite chunk-heuristic shift from the 3-deleted / 3-added component reshuffle (same behavior the 2026-06-08 technical-debt-sweep row documented), not a new eager import. Bumped initial to 162000 for headroom. |
| 2026-06-10 | map-role-band | 161000 | 63000 | 476000 | 274000 | feat(matches): Geography Map × Role performance band (full-width heatmap after the Campaign Log) + 1M window option on both heatmaps. New `MatchMapRoleBand.vue` (3 role rows × all-maps-grouped-by-type grid) + `mapRoleCounts` windowed dossier aggregate. Net ~3.7 KB total JS + ~3.4 KB total CSS — all in the lazy MatchesView chunk. Initial budgets UNCHANGED: `winrateVolumeFill` was deliberately split into `match-heatmap-helpers.ts` (band-only import) instead of `match-helpers.ts`, which App.vue pulls into the initial chunk — keeping the initial JS flat (160857 B, under the 161000 cap). |
| 2026-06-10 | design-system-tightening | 161000 | 63000 | 470000 | 268000 | refactor(ui): design system tightening (1.0 plan §C subset). Settings section dividers (1 selector + 4 lines) + Day theme pulse halo (box-shadow on records-pulse keyframes) + danger-confirm pulse keyframe + reduced-motion fallback in MatchCardDanger.vue. Net 30 B over the prior CSS cap (62030 vs 62000). Bumped to 63000 for headroom on PR #8 (split large components) which will shuffle some CSS between scoped blocks. |
| 2026-06-10 | ux-first-run-and-error-states | 161000 | 62000 | 470000 | 268000 | fix(ux): first-run + error states (1.0 plan §C). New `error-helpers.ts::plainLanguageError` translator (~7 raw-Go regex → CTA mappings) imported synchronously by App.vue + `setError`/`setErrorFromRaw`/`clearError`/`errorRetry` seams + Retry/Dismiss banner DOM. Net 264 B over the prior cap (160264 vs 160000). Bumped to 161000 for headroom on this PR's follow-ups in the same area; the translator is intentionally NOT lazy because it's called on every error-setting site at the top of App.vue. |
| 2026-06-09 | single-button-game-data | 160000 | 62000 | 470000 | 268000 | feat(updates)!: single "Update game data" button + diff preview manifest. UpdateCheckModal rewritten — Release sub-row deleted (smaller), but new freshness header + counts headline (display-font sizing) + manifest grid (3-col + kind chips + ± color states) add ~5 KB of CSS net. Total JS actually drops slightly because the release-channel state machine + ApplyDataUpdate wrapper are gone. |
| 2026-06-09 | live-data-channel | 160000 | 62000 | 470000 | 263000 | feat(updates): from-main YAML channel + Sync from main UI. UpdateCheckModal grew a second sub-row + state machine + ApplyMainDataUpdate wrapper + extended UpdateInfo with MainStatus. Net ~3 KB total JS over the previous bump (modal still lazy; the extra bytes are in the lazy chunk, not initial). |
| 2026-06-09 | updates-modal-banner | 160000 | 62000 | 465000 | 263000 | feat(updates)!: replace silent roster fetch with explicit modal + reminder. UpdateCheckModal (lazy ~6.6 KB JS + ~3 KB CSS) + UpdateReminderBanner (~2 KB JS + ~2 KB CSS) + useUpdateReminder + extended UpdateInfo wiring. Net ~6.5 KB total JS / ~8 KB total CSS / ~1.5 KB initial CSS (banner styles in App.vue). |
| 2026-06-08 | leaf-virtual-integration | 160000 | 60000 | 458000 | 254000 | Item 1 integration — useVirtualWindow wired into MatchesView for the flat (groupBy='none') leaf-row path. Net ~3 KB JS (window-mode geometry + spacer template branch + auto-scroll-into-view + measureLeafHeight). |
| 2026-06-08 | source-picker-callout | 160000 | 60000 | 455000 | 254000 | Item 13 surface B — ContextualCallout + useContextualCallout primitives landed in PR #235 but didn't ship in any chunk until a consumer (ScreenshotSourcePicker) wired them in. Net ~2 KB JS (callout SFC + composable) + ~1.2 KB CSS (callout styles). |
| 2026-06-08 | hero-maptype-heatmap | 160000 | 60000 | 450000 | 252000 | Item 2 — Hero × map-type heatmap dossier widget + the new provideNarrow/useNarrow injection seam wiring. Net ~3 KB JS (widget SFC + helper + narrow seam) + ~0.5 KB CSS (grid styles). |
| 2026-06-08 | ui-polish-set | 160000 | 60000 | 445000 | 250000 | UI polish set (items 3 / 4 / 5 / 6 / 7 / 8 / 10 / 12 from the UI recommendations backlog): TypeaheadDropdown + inline tag autocomplete + bulk-tag + extended right-click menu + leaf hover preview + smart-empty suggestions + saved-set presets + supported-formats surface + re-parse progress. Combined ~22 KB JS + ~8 KB CSS — CSS budget bumped during commit 7 (saved-set presets footer surface). |
| 2026-06-08 | technical-debt-sweep | 156000 | 60000 | 422000 | 242000 | match-helpers.ts split into 5 topic files. Total JS dropped slightly, but Vite's chunking heuristic hoisted the smaller new modules into the initial chunk, lifting initial JS ~10 KB. Tradeoff is intentional — readability of the topic split outweighs the chunk-boundary shift; total stays under cap. |
| 2026-06-08 | #227 | 146000 | 60000 | 422000 | 242000 | Parser tightening (length-gated fuzzy Pass-2) + the Reference-data-gaps UI on the Unknown tab landed alongside the screenshot-source picker. Combined coverage. |
| 2026-06-08 | #226 | 146000 | 60000 | 422000 | 242000 | Windows screenshot source picker (4-card grid) — net JS +14 KB across `ScreenshotSourcePicker.vue` + first-run wiring. CSS bumped to absorb the picker grid styles. |
| 2026-06-05 | #224 | 146000 | 60000 | 408000 | 230000 | Parser fuzzy fix + `hero_raw`/`map_raw` schema + Unknown-hero leaf chip + detail-panel gap banner. |
| pre-2026-06 | — | varies | varies | varies | varies | Prior bumps stacked one-line rationales onto the comment in `scripts/ci/check-bundle-size.sh`. Anyone curious can `git log -p scripts/ci/check-bundle-size.sh` to walk the older bumps; representative ones include `19febaf chore(bundle): bump JS+CSS budgets for the PR 6 sort+group dropdown` and the various PR D/E/F dashboard waves. |

## When to bump

- **A real feature needs the room.** The 2026-06-08 audit reset the
  floor lower than the previous "just bump it" drift; future bumps
  should be specific and justified.
- **Substantial modal surfaces should ride
  `defineAsyncComponent(() => import(...))`** so they land in their
  own chunk and stay out of the initial budget. The detail panel,
  screenshot lightbox, and cheatsheet are the pattern to mirror.
  `App.lazy-views.test.ts` is the regression guard that fails if a
  static import sneaks back in.
- **Don't bump to silence noise.** If a non-feature PR is pushing
  the budget, that's a bug — investigate before lifting the cap.

## Where this is checked

- `scripts/ci/check-bundle-size.sh` — the assertion. Run by CI's
  "Enforce bundle-size budget" step + lefthook's pre-push.
- `.github/workflows/ci.yml` — the CI invocation.
- `lefthook.yml` — the pre-push invocation (uses the script's
  defaults, no env overrides).

## 2026-08 — total JS 1528000 → 1534000

The Elo statistical-coherence pass: the pure verdict engine
(`elo-verdict.ts`), ceiling credible ranges, the decay-aware simulator
fields, and the honest low-n copy across the cards, net of deleting the
IG-mixture timeline layer (`posteriorClimbQuantiles`). Measured overrun was
536 B; the bump keeps the usual ~5 KB working headroom.

## 2026-08 — 1534000 → 1542000 (total JS)

The climb-focused dossier rework: three new widgets (Recent form,
After-N-losses, Session depth), the form/loss-streak momentum metrics,
winrate-judged time buckets, layout migration v2, and the data-table's
KDA + Source columns. Measured overrun was 2,898 B (~3.4 KB of feature
code in the MatchesView chunk); the bump keeps the usual ~5 KB working
headroom.

## 2026-08 — 1542000 → 1553000 (total JS)

The single-transport migration: the hand-written dual-transport api.ts
(Call.ByName RPC + fetch, 1,178 lines) became a thin facade over the
@hey-api/openapi-ts generated SDK, whose bundled fetch client + typed
operations land in the lazy api-client chunk. Measured overrun was
5,529 B (+10.6 KB of generated client, net of ~700 deleted hand-written
lines; initial JS unchanged). The bump keeps the usual ~5 KB working
headroom.

## 2026-08 — initial JS 162000 → 190500, total JS 1553000 → 1581000

@tanstack/vue-query lands in the eager shell (the QueryClient + plugin
register in main.ts so store-setup-time observers work). Measured
overruns: initial +23,293 B over budget (+28,029 B of library + the
queries/client defaults + banner wiring), total +22,558 B. Server state
moves out of the Pinia stores into the query cache over the following
commits, which deletes hand-rolled loader/invalidation code from the
lazy chunks. Both bumps keep the usual ~5 KB working headroom.

## 2026-08 — initial JS 190500 → 319000 (METRIC CHANGE) + total 1581000 → 1593000

Two unrelated things in one row, so read them separately.

**The initial-JS metric changed.** It now measures the entry GRAPH — the
entry script plus every chunk `index.html` modulepreloads — where it used
to measure `index-*.js` alone. The old number was always a slice of what
the browser actually downloads before first paint, and it went badly wrong
the moment the bundler hoisted shared eager code into its own chunk: this
PR's `queries/client.ts` losing its top-level `makeQueryClient()` side
effect was enough to move ~112KB of eager code into an `app-*.js` chunk,
which the gate cheerfully reported as an *improvement* (185KB → 73KB) that
no user experienced. Measured entry graph is 313196 B; the budget is that
plus the usual ~5KB working headroom. **Initial-JS rows above this line
are not comparable to rows below it.**

**Total JS +12.4KB** — the five binary endpoints (backup, restore, export
bundle, export diagnostic, import) now go through the generated SDK
instead of hand-rolled `fetch` calls, pulling their generated operations
and the blob/body-serializer paths into the bundle. The hand-written
fetch/Content-Disposition/error code they replaced comes back out. What it
buys: compile-time-checked request bodies on endpoints that previously
hand-built snake_case JSON, and one error mapper instead of two.

## 2026-08-16 — coaching session (the Film Room)

| metric | old | new | measured |
|---|---|---|---|
| initial JS | 319000 | 331000 | 325565 |
| initial CSS | 76000 | 80000 | 78007 |
| total JS | 1605000 | 1660000 | 1647634 |
| total CSS | 372000 | 396000 | 389658 |

The eager cost is the coach store, the write gate (every writer calls it,
so it cannot be lazy), and the api facade wrappers; on the CSS side it is
`paper.css` and its token family, eager because the loan slip and the
session rule render on every tab while a session is open.

Everything a coach only sees inside a session is lazy — the film room, the
return sheet, the loan slip and the nav strip each load on first use, and
`App.lazy-views.test.ts` fails if one of them drifts back into the entry
graph. That test is the reason the initial number grew by 6.5KB rather
than by the ~55KB the feature actually weighs.

## 2026-08-18 — the moments feature, player side (#700)

| budget | from | to | measured |
|---|---|---|---|
| initial JS | 332500 | 332500 | 332192 |
| total JS | 1698000 | 1703000 | 1700179 |

Phase 1 already paid for the coach's cue strip. This row is the rest of the
feature: the player's own strip in the match journal, the returned-note
rendering, and the palette's two coaching actions.

Initial JS did not move, and that is the number worth watching. The journal
rides the lazy match-detail chunk and the film room its own, so a moment's
worth of new code costs nothing before someone opens a match. The coach store
was already eager — the app must know whether a session is open before any
view renders — and nothing here added to it.

## 2026-08-18 — the coaching flow fixes (#700)

| budget | from | to | measured |
|---|---|---|---|
| initial JS | 332500 | 336000 | 335003 |
| total JS | 1703000 | 1706000 | 1702966 |

Initial JS moved this time, and deliberately. The coaching inbox banner is
first-paint by construction, exactly as the session store beside it is: the
app has to know a review is waiting before any view renders. It used to sit
inside the lazy Matches view, which is why a player who imported notes and
then went to Settings, Parse or Unknown had no sign on three of six tabs that
anything was waiting. Measured cost 1793B for the banner and its returns
store, 568B for the receipt strip that says where an exported file went.

The rest — the Settings player-handle row, the return sheet's discard flow —
rides lazy chunks and shows only in the total.

## 2026-08-18 — the 07 Reviews tab (reviews-tab campaign, phase 1)

| budget | from | to | measured |
|---|---|---|---|
| initial JS | 336000 | 336000 | **331896** (down from 335320) |
| total JS | 1706000 | 1710000 | 1706142 |
| total CSS | 402000 | 404000 | 402432 |

A seventh tab, and the film room moved inside it. The tab is one lazy chunk
(the view, the shelf index, one pure helper), so its bytes show only in the
total.

Initial JS went **down** by 3.4KB, which is the number worth noticing. The
room's props/emits wiring, `useOWData` and its labels, and the masthead's
"park the tab stop on Matches while the room is up" special case all lived in
`App.vue` because the room was App's own view; they left for the lazy Reviews
view when it stopped being one. The masthead also became a `v-for` over the
tab descriptor, which cost nothing measurable and killed six hand-written
buttons.

## 2026-08-19 — self review (reviews-tab campaign, phase 3)

| budget | from | to | measured |
|---|---|---|---|
| initial JS | 336000 | 340000 | 338381 (up from 331896) |
| total JS | 1710000 | 1726000 | 1724273 |
| total CSS | 404000 | 406000 | 404323 |

The player's own review sitting, in the same room. Most of it rides the
lazy Reviews and film-room chunks: the sitting store, the sheet pieces
(record, tally, summary) that the coach sheet and the sitting's sheet now
both compose, the sitting's sheet and shelf card, and `useReviewDrafts` —
the note/moment write rules carved out of the coach store, which got
smaller by exactly those rules. What reached the initial chunk is the
eleven generated SDK functions, the bulk bar's "Review these" button, and —
after the phase's review — the sitting store itself, because the keyboard
cheatsheet (an eager overlay) advertises the reel bindings while the room is
open in EITHER voice and has to ask the sitting store too. Initial JS is 1.6KB
under its budget; the next eager addition pays for itself.

## 2026-08 — reviews UX pass (total JS 1726000 → 1736000, total CSS 406000 → 409000)

The adversarial UX review of the 07 tab: quick-pick starts on the index
(`latestSessionKeys` + a last-N sort), the `reviewSet` narrow clause behind
"Show these matches →", the palette's "Review my last session" action, the
one-shot pick-hint strip over the Matches list, armed destructive states on
the shelf card and the journal block, and the room's voice threading.
Measured 1731092B JS / 406134B CSS. The index and room bytes ride the lazy
Reviews chunk; the initial graph gained only the palette action, the
ui-store hint flag and the clause — initial JS stayed under its unchanged
340000 budget (339107B).

## 2026-08 — reviews UX pass, tiers 2–3 (initial JS 340000 → 344000, total JS 1736000 → 1742000)

The sent ledger + coach roster (two new routes end to end), remove-a-match
from the desk, read-again + summary on the received card, the sitting's
masthead bridge, and the what's-new strip. The strip is a lazy chunk gated
from the masthead, so a dismissed pointer costs zero bytes on boot; what
grew the initial graph is eager by nature — the palette action, the
masthead gate, and api.ts's facades for the new routes. Measured 340821B
initial / 1738978B total.

## 2026-08 — Send to Coach, and one dialog shape instead of two

`MAX_INITIAL_CSS_BYTES` 80000 → 82000, `MAX_TOTAL_CSS_BYTES` 415000 → 418000.

The new surface is the Send-to-Coach dialog — the manifest of what is going
out, the replay-code gap each row does or does not have, and the panel that
sends you to fix the ones missing one. Sharing used to be a checkbox inside a
dialog labeled for backups.

Its dialog chrome is free. The capped-sheet shape — pinned head, scrolling
middle, pinned actions — had been spelled out twice by the time there were two
such dialogs, and one copy was missing all three rules that make it work, which
is why the export dialog was unreachable at any window under ~840px. It is now
the `.sheet-*` family in `styles/system-alert.css`. Total CSS went DOWN 1165B
across that extraction (416393B → 415228B).

Initial CSS rose 748B in the same move, and that is the trade, not a
regression: a cross-cutting family belongs in the eager global sheet, where
Vue can no longer emit it once per scope hash. The same bookkeeping the
2026-08 "404000 → 402000, DOWN" row records, run in the other direction.

Measured 80213B initial / 415228B total.

## 2026-08 — the note editor

`MAX_TOTAL_JS_BYTES` 1768000 → 2124000. Nothing else moved.

The largest single dependency this app has taken: +350782B raw, of which
345591B is one chunk — ProseMirror plus `@tiptap/core` and eleven extensions.
Gzipped, the number a reader waits for, that chunk is 102KB.

What it buys is that a note stops lying about itself. Notes have always been
markdown written into a bare `<textarea>`: you typed `**hold the angle**`, you
looked at asterisks, and the only way to learn what your coach actually
received was to leave the room and open the note block. The toolbar made it
worse — pressing **Title** inserted a `#` and nothing on screen changed. The
editor renders as you type now, against the *same* grammar the exported ledger
renders, pinned case-for-case by the fixture both markdown implementations
already answer to.

**`MAX_INITIAL_JS_BYTES` did not move, and that is the load-bearing part.**
The editor is behind a dynamic import in `NoteWriter`, which sits behind two
already-lazy views, so it never enters `index.html`'s modulepreload graph —
measured 347482B initial against the 348000 ceiling.

That boundary is more fragile than a byte budget can express. In the first
draft of this work `NoteWriter` imported a length constant from
`note-tiptap.ts`, and that one static import dragged every `@tiptap` package
into `NoteWriter`'s own chunk — the `defineAsyncComponent` still present, still
doing nothing, total JS at 2.12MB with none of the laziness. The constant moved
to `note-doc.ts` (where it belongs anyway: the cap is on the serialized
markdown), and `App.lazy-views.test.ts` now asserts the module graph directly —
exactly two files may statically import `@tiptap`. Proven by mutation: put the
import back and that test fails.

Measured 2117506B initial / total; cap set ~6.5KB above per the convention.
| 2026-08-21 | coach-replay-code | initial JS | 348500 → 352500 | The coach store's eager surface: four replay-session methods, the observed-context writer, three new api.ts facades, and the fold from session refs into the sheet's input shape. Measured 351570B. Records that the replay-session commit shipped over the old cap unnoticed — the bundle gate runs in CI, not in `task lint`. |
| 2026-08-21 | coach-replay-code | total JS | 2124000 → 2152000 | Mostly the review sheet's lazy chunk (15KB): the builder plus the app's real `tokens`/`themes`/`paper`/`note-prose` inlined as strings, so the standalone page paints from the same bytes the app does. Fetched only by a coach who exports. |
| 2026-08-21 | coach-replay-code | total CSS | 418000 → 419000 | Scoped styles for the three new coaching surfaces (entry modal, in-room add-a-code, observed-context editor). `coach-sheet.css` does NOT appear here — it is inlined as a string, so it counts against total JS. |
| 2026-08-24 | film-room-audit | total JS | 2152000 → 2166000 | Fifty-one UX fixes across the review flow's lazy chunks: verdict roving + armed confirms (return sheet), draft stash + fold cue (send dialog), disclosures/undo/autogrow (film room), the codes modal restyle. Initial JS unmoved — nothing joined the eager graph. Measured 2160078B. |
| 2026-08-24 | film-room-audit | total CSS | 419000 → 423000 | The same campaign's scoped styles: verdict chips, the sticky fold cue, the numbers disclosure, visible blocked-reason lines, the codes dialog on the send dialog's grammar. Measured 421518B. |
| 2026-08-25 | coaching-s-cuts | initial JS | 356500 → 358000 | The coach store's eager surface: kind threading + roster/dossier invalidation hooks (the query module was already eager via the sitting store). The fork, dossier and drawer are all lazy. Measured 356830B. |
| 2026-08-25 | coaching-s-cuts | total JS | 2166000 → 2174000 | The campaign's lazy chunks: identity fork + typeahead, the player dossier and its notes query, the earlier-notes drawer, team-voice branches. Measured 2168268B. |
| 2026-08-25 | coaching-s-cuts | total CSS | 423000 → 427000 | Scoped styles for the dossier panel, the orphan drawer and the fork row. Measured 424565B. |
| 2026-08-31 | dismiss-and-parse-accounting | initial JS | 358000 → 360000 | Honest parse accounting's eager slice: the {count, parked} pending shape through the store, parse-complete summary threading (event narrowing + finishParseRun toast state), the Run Parse copy states. The outcome toast is a lazy overlay chunk. Measured 358152B. |
| 2026-08-31 | dismiss-and-parse-accounting | total JS | 2174000 → 2177000 | The campaign's lazy chunks: ParseOutcomeToast, the Dismiss extension (every-file loop + the ambiguous card's zone), the ref-gap acknowledge disclosure, the parked badge + Retry. Measured 2175021B. |
| 2026-08-31 | seasonal-recap-and-attachments | total JS | 2191000 → 2199000 | The expanded writing surface (teleported dialog, word count, Markdown-mode preview pane) plus the send-to-coach message moving onto the shared editor, which puts the 9696B NoteWriter chunk in the reviews path too. Shared, not duplicated; all lazy — initial JS measured 360160B under an unchanged 362000. Measured 2195094B. |
| 2026-08-31 | seasonal-recap-and-attachments | initial JS | 362000 → 364000 | The analytics kernels (SR-denominated rates, queue-gap split, hero concentration). Eager by construction — they hang off `useMatchesMomentum`, which the matches store builds during setup. The widgets that read them are lazy. Measured 362688B. |
| 2026-08-31 | seasonal-recap-and-attachments | total JS | 2199000 → 2208000 | The lazy half: four analytics widgets plus the moment-attachment UI on the cue row. Measured 2203885B. |
| 2026-09-08 | window-geometry | total JS | 2236000 → 2242000 | The change itself is under 1KB (the reset endpoint's generated SDK entry, the Settings row, the store action). The bump exists because measuring it showed the previous row's figure was stale: a clean build of `main` came in at 2234405B against a recorded 2228464B, leaving 600B of real headroom rather than the 7.5KB the comment implied. Re-baselined so the next change trips on its own weight. Measured 2235392B.
| 2026-09-16 | security-hardening | total CSS | 427000 → 428000 | The About dialog's refused-update notice: one callout rule and one line rule in `SelfUpdateCta.vue`, +315B. A clean build of the branch base measured 426897B, 103B under the cap rather than the ~2.4KB the last total-CSS row implied, so any honest change would have tripped it. Initial JS moved +288B (the refusal classifier and the check that ties a refusal to its release, both in the eager app store) and stays under its unchanged cap. Measured 427212B. |
| 2026-10-06 | spacing-grid | initial CSS | 82000 → 86000 | Spacing joins the token scale: ~1,900 padding/margin/gap literals became `var(--space-N)` references, plus the shared menu/button/segmented families moving into the eager sheet. Raw grows; gzipped CSS fell 63470 → 61567B. Measured 85200B. |
| 2026-10-06 | spacing-grid | total CSS | 428000 → 432000 | Spacing snap +16.6KB raw, then −12.7KB from collapsing per-view menu, segmented-control and mono-button copies into shared families. Measured 430940B. |
| 2026-10-06 | spacing-grid | initial JS | 366000 → 367000 | Shared-family class names on eager masthead/toolbar templates, +144B against a base with 4B of headroom. Measured 366140B. |
| 2026-10-06 | mono-buttons-and-elevation | initial CSS | 86000 → 85000 | Ratchet: remaining mono buttons onto `.btn-mono`, outer shadows onto the elevation scale. Measured 83802B. |
| 2026-10-06 | mono-buttons-and-elevation | total CSS | 432000 → 411000 | Ratchet: ~45 components stopped spelling out the mono button and 41 shadows became tokens. Measured 409225B (gzipped 59496B). |
| 2026-10-17 | profile-screenshot-claims | initial JS | 367000 → 368000 | The masthead profile switcher holds a switch behind a notice when the folder has unparsed screenshots (+1209B in the entry chunk) plus the takeover endpoint's facade. Lazy-loading the notice saved only 425B and still tripped. Measured 367823B. |
| 2026-10-17 | profile-screenshot-claims | total JS | 2242000 → 2245000 | The Parse tab's row for screenshots other profiles own (+2226B, lazy Ingest chunk), the switch notice and the takeover SDK entry: +3678B over main. Measured 2243744B. |
| 2026-10-25 | parse-problem-reports | initial JS | 368000 → 369000 | The report facade (preflight SDK entry, the export's request body) and the lazy dialog's import map in the overlay cluster: +1006B over a clean main build of 367720B. The dialog, store and button are lazy. Measured 368726B. |
| 2026-10-25 | parse-problem-reports | total JS | 2245000 → 2252000 | The report dialog, its composable and store, the issue-link builder and the button on three surfaces, all lazy: +8260B over main (2243159B). Measured 2251419B. |
| 2026-10-25 | parse-problem-reports | total CSS | 411000 → 412000 | The dialog's scoped styles in their own lazy chunk: +1929B over main (409628B). Measured 411557B. |
| 2026-10-28 | security-and-weekly-deps | initial JS | 369000 → 379000 | Headroom policy: every budget now sits ~2% over measured instead of ~1KB, so an unattended dependency PR absorbs routine drift (#802 tripped on +1.7KB of vue/pinia/tiptap patches). Features that spend the margin restore it to ~2% when they bump. Measured 370764B. |
| 2026-10-28 | security-and-weekly-deps | initial CSS | 85000 → 87000 | Headroom policy (see initial JS row). Measured 84336B. |
| 2026-10-28 | security-and-weekly-deps | total JS | 2252000 → 2304000 | Headroom policy (see initial JS row); #802 tripped on +5.7KB. Measured 2257895B. |
| 2026-10-28 | security-and-weekly-deps | total CSS | 412000 → 420000 | Headroom policy (see initial JS row). Measured 411119B. |
| 2026-10-28 | vendor-split | initial JS | 369000 → app 219000 + vendor 160000 | METRIC CHANGE. Third-party code now builds into `vendor-*` chunks and the gate budgets it separately, so a library patch release no longer trips the app cap (the weekly Dependabot group in #802 failed on +2KB of Vue and Pinia growth). App keeps ~1KB headroom (measured 218070B); vendor gets ~5% (measured 151472B with #802's library bumps). Not comparable to earlier rows. |
| 2026-10-28 | vendor-split | total JS | 2252000 → app 1094000 + vendor 1224000 | Same split. App measured 1092629B; vendor measured 1164869B with #802's library bumps, +5% for library releases. |
| 2026-10-29 | vendor-split | app JS (both) | 379000 / 2304000 → 219000 / 1094000 app | Reconciles with the row set above: #805 gave every budget ~2% so dependency drift would pass. With third-party code in its own `vendor-*` budget (~5%), the app JS budgets return to the tight ~1KB ratchet; CSS keeps #805's ~2%. |
| 2026-11-14 | parse-run-lifecycle | initial app JS | 219000 → 223000 | The explicit parse-run machine (one union, one transition function, resync snapshots by generation), the SSE reopen after a non-200 answer and the Tesseract re-check after attach. Boot-time code under the parse store, so it cannot be lazy. +3776B over main's 218070B. Measured 221846B. |
| 2026-11-14 | parse-run-lifecycle | total app JS | 1094000 → 1098000 | Same change, plus its Settings and status-bar readers. +4069B over main's 1092609B. Measured 1096678B. |
| 2026-11-14 | frontend-state | initial app JS | 223000 → 231000 | Frontend state-machine pass: per-key autosave union, coach session union, profile-switcher union, self-update step function, shared swap hold, cache-backed settings. Boot-time stores and masthead chrome, so it cannot be lazy. +7500B over main's 222496B (after #818). Measured 229996B. |
| 2026-11-14 | frontend-state | total app JS | 1098000 → 1109000 | Same pass, plus its lazy readers (first-run union, export and replay-code dialogs, candidate picker). +10487B over main's 1097328B (after #818). Measured 1107815B. |
| 2026-11-23 | ocr-crosscheck | initial app JS | 231000 → 234500 | The flagged-reading review's eager slice: field-flags.ts (the matches store leaves openly flagged readings out of every record at boot), the store's flag lists and counts, the Unknown badge counting open flags, the ui store's as-read selection, and three new api facades. The review UI is lazy. A statPath import had first pulled the whole override editor (2138B) into the entry graph; that path is now spelled in place. +3271B over main's 230096B. Measured 233367B. |
| 2026-11-23 | ocr-crosscheck | total app JS | 1109000 → 1130000 | Same eager slice, plus the lazy review: the Unknown tab's section and card, the dossier notice, the source crop beside each read value, crop geometry and sources, the confirm/edit rules, field labels and the field-regions query. +20676B over main's 1108243B. Measured 1128919B. |
| 2026-12-09 | match-markers | initial app JS | 234500 → 238500 | The capture assist's eager slice: masthead capture strip, checklist composable, chime, capture queries, match-marked wiring, api facades. The strip shows whenever the watcher runs, so it stays eager. +4168B over main's 233505B. Measured 237673B. |
| 2026-12-09 | match-markers | total app JS | 1130000 → 1137500 | Same eager slice plus the Settings hotkey row, its recorder and the accelerator helper. +7402B over main's 1129058B. Measured 1136460B. |
| 2026-12-09 | capture-tracker | initial app JS | 238500 → 240500 | main.ts choosing app vs pop-out tracker, the strip's Pop out button and placement query, capture-tracker-changed wiring. The tracker window is a lazy chunk. +1709B over main's 237673B. Measured 239382B. |
| 2026-12-09 | capture-tracker | total app JS | 1137500 → 1142000 | Same eager slice plus the lazy tracker window and the Settings placement row. +4654B over main's 1136460B. Measured 1141114B. |
