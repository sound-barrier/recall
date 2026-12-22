/**
 * Accessibility audits via axe-core — every VIEW × every THEME.
 *
 * This used to be two partial loops: all views against `dark`, plus the
 * matches view against each theme. That covered 9 of the 24 cells and
 * left a hole exactly where the bugs were — Settings, Parse, Unknown,
 * Compare and Elo were never contrast-audited outside `dark`. The Day
 * palette deliberately splits `--accent` (chrome; bright OW orange) from
 * `--accent-text` (readable type; deeper rust), and the views outside
 * the audited cell had drifted onto `--accent` for small type, landing
 * at ~1.9:1 against the cream surface. Nothing failed, because nothing
 * looked.
 *
 * The matrix is now complete, and `_theme-matrix.ts` seeds a record
 * corpus so the dense surfaces (dossier widgets, Campaign Log, leaf
 * rows, rank block, unknown triage) actually render for axe instead of
 * every view showing its empty state.
 *
 * Baseline policy: zero violations on wcag2a/wcag2aa/wcag21a/wcag21aa.
 * Don't silence axe rules globally (e.g. `.disableRules(['color-
 * contrast'])`) — that hides ALL new contrast bugs across the app.
 *
 * Sister files: smoke.spec.ts (functional smoke + keyboard nav),
 * a11y-theme-snapshot.spec.ts (structural + design-system probes).
 */
import AxeBuilder from '@axe-core/playwright'

import { test, expect } from '../_fixtures'
import {
  VIEWS, THEMES, openView, pinTheme, seedFocus, seedProfiles, seedReviewsEmpty, silenceParseEvents,
} from '../_theme-matrix'

// A session that is still running: three games inside the 3-hour gap, the
// newest carrying a readable rank pill and a meter move, so the rail renders
// every part it has — pill, tally, movement and the partial-read note.
function liveSession() {
  const pad = (n: number) => String(n).padStart(2, '0')
  return [90, 50, 10].map((minutesAgo, i) => {
    const when = new Date(Date.now() - minutesAgo * 60_000)
    return {
      match_key: `live-${i}`,
      source_files: [`live-${i}.png`],
      queue_type: 'role',
      data: {
        map: 'rialto', playlist: 'competitive', hero: 'lucio', role: 'support',
        result: i === 2 ? 'defeat' : 'victory',
        date: `${when.getFullYear()}-${pad(when.getMonth() + 1)}-${pad(when.getDate())}`,
        finished_at: `${pad(when.getHours())}:${pad(when.getMinutes())}`,
        rank: 'gold', level: 2, rank_progress: 55, change_percent: i === 2 ? -20 : 21,
      },
      parsed_at: when.toISOString(),
    }
  })
}

// Force `prefers-reduced-motion: reduce` for every a11y test so the
// site's @media rule collapses every animation/transition to 0.01ms.
// Without this, axe-core's color-contrast check samples mid-animation
// alpha (the view-fade-in keyframes ramp opacity 0→1) and reports
// perfectly legible colors as failing. Setting it via `use.reducedMotion`
// in playwright.config.ts has no effect — the project-level
// `use: { ...devices['Desktop Chrome'] }` shadows the top-level, and
// re-asserting it inside the project still doesn't take.
// page.emulateMedia() is the only reliable lever as of Playwright 1.60.
// Accessibility audits SHOULD run in reduced-motion mode anyway —
// animations must not mask contrast issues.
test.beforeEach(async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
})

async function runAx(page: import('@playwright/test').Page) {
  // wcag2a + wcag2aa is the standard combination most regulators
  // and contracts care about. wcag21a/wcag21aa adds the WCAG 2.1
  // additions (mobile, low-vision); fine to include on a desktop
  // app since they're additive.
  return new AxeBuilder({ page })
    .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'])
    .analyze()
}

for (const theme of THEMES) {
  for (const view of VIEWS) {
    test(`a11y: ${view.name} view (${theme} theme) has no axe violations`, async ({ page }) => {
      await openView(page, view.tabId, theme)

      const results = await runAx(page)
      expect(results.violations, JSON.stringify(results.violations, null, 2)).toEqual([])
    })
  }

  // The hand-entry form, which the matrix above never reaches: it is a modal,
  // so every one of its controls is behind a click no view sweep performs. It
  // holds a note EDITOR now — a contenteditable that has to carry its own
  // accessible name, because `for` cannot point at one.
  test(`a11y: manual-entry modal (${theme} theme) has no axe violations`, async ({ page }) => {
    await openView(page, 'tab-matches', theme)
    await page.locator('[data-add-match]').click()
    await page.locator('[data-add-match-full]').click()
    await expect(page.locator('.mm-modal')).toBeVisible()
    await expect(page.getByRole('textbox', { name: 'Notes' })).toBeVisible()

    const results = await runAx(page)
    expect(results.violations, JSON.stringify(results.violations, null, 2)).toEqual([])
  })

  // Settings with the OCR engine MISSING. CI installs Tesseract, so the
  // matrix above only ever audits the found state; the not-found pill sits
  // inside a row that is itself alert-tinted, and the stacked tints put its
  // loss-red label under AA on Day and High contrast while every CI run
  // stayed green. Pinned by mock so it no longer depends on the runner.
  test(`a11y: settings with Tesseract missing (${theme} theme) has no axe violations`, async ({ page }) => {
    await page.route('**/api/v1/settings/tesseract', route => route.fulfill({
      status: 200, contentType: 'application/json', body: JSON.stringify({
        path: '/usr/bin/tesseract', found: false, version: '', supported: false,
        error: 'not found', platform: 'linux',
      }),
    }))
    await openView(page, 'tab-settings', theme)
    await expect(page.getByText('Not Found', { exact: true })).toBeVisible()

    const results = await runAx(page)
    expect(results.violations, JSON.stringify(results.violations, null, 2)).toEqual([])
  })

  // The Unknown tab's bulk bar, which the matrix above never reaches either:
  // it is `v-if="selectedCount > 0"`, so a sweep that ticks nothing never
  // renders it, and its whole chrome — the count line, the armed destructive
  // fill — would ship uncontrasted in all four themes.
  test(`a11y: Unknown bulk bar, armed (${theme} theme) has no axe violations`, async ({ page }) => {
    await openView(page, 'tab-unknown', theme)
    const box = page.getByRole('checkbox').first()
    await expect(box).toBeVisible()
    await box.click()

    // Armed as well as raised: the confirm is a filled destructive button, a
    // different color pairing from the one that armed it.
    const dismiss = page.getByRole('button', { name: /^Dismiss / })
    await expect(dismiss).toBeVisible()
    await dismiss.click()
    // Past the swap hold, as above: an aria-disabled confirm is exempt from
    // color-contrast, so a scan inside the hold never checked this fill.
    await expect(page.getByRole('button', { name: /^Confirm dismissing / })).not.toHaveAttribute('aria-disabled', 'true')

    const results = await runAx(page)
    expect(results.violations, JSON.stringify(results.violations, null, 2)).toEqual([])
  })

  // The filled `.btn.danger` confirm, which no sweep renders: every one sits
  // behind an arming click. Dark's pairing read 2.02:1 for months behind exactly
  // that click, invisible to every cell of the matrix above.
  test(`a11y: Settings re-parse confirm, armed (${theme} theme) has no axe violations`, async ({ page }) => {
    await openView(page, 'tab-settings', theme)
    await page.locator('.advanced-summary').click()
    await page.getByRole('button', { name: /^Re-parse all/ }).click()
    // Wait out the swap hold: while it is aria-disabled, axe exempts the
    // button from color-contrast and the scan would pass a bad pairing (it
    // passed Dark's 2.02:1 until this wait was added).
    await expect(page.getByRole('button', { name: 'Confirm re-parse' })).not.toHaveAttribute('aria-disabled', 'true')

    const results = await runAx(page)
    expect(results.violations, JSON.stringify(results.violations, null, 2)).toEqual([])
  })

  // The expanded writing surface, which the matrix cannot reach either: it is
  // two clicks deep (open a match, activate the journal) and then teleported
  // to <body>, so it is not inside any view the sweep walks. Scanned in
  // Markdown mode, where its second pane is up and the source and the preview
  // sit on the same ground.
  test(`a11y: expanded note writer (${theme} theme) has no axe violations`, async ({ page }) => {
    await openView(page, 'tab-matches', theme)
    await page.locator('.leaf-row').first().click()
    await expect(page.locator('aside.detail-panel')).toBeVisible()
    // The seeded matches carry no note, so the journal already shows its
    // editor rather than a preview to click through.
    await page.getByRole('button', { name: 'Expand Note' }).click()
    await expect(page.getByRole('dialog', { name: 'Note' })).toBeVisible()
    await page.getByRole('button', { name: 'Markdown', exact: true }).click()
    await expect(page.getByRole('region', { name: 'Preview' })).toBeVisible()

    const results = await runAx(page)
    expect(results.violations, JSON.stringify(results.violations, null, 2)).toEqual([])
  })

  // The live session rail, which the matrix cannot reach twice over: it is
  // off by default, and the audit corpus's newest match is a day old, so no
  // session is running. Seeded with its own fresh corpus and the preference
  // pre-set, because a bar that sits above every view on every tab is exactly
  // the surface a contrast miss would follow the player around on.
  test(`a11y: live session banner (${theme} theme) has no axe violations`, async ({ page }) => {
    await pinTheme(page, theme)
    await silenceParseEvents(page)
    await seedProfiles(page)
    await seedReviewsEmpty(page)
    await seedFocus(page)
    await page.addInitScript(() => {
      try { localStorage.setItem('recall.sessionBanner', 'true') } catch (_) { /* sandboxed */ }
    })
    await page.route('**/api/v1/matches', (route) => route.fulfill({
      status: 200, contentType: 'application/json', body: JSON.stringify(liveSession()),
    }))
    await page.goto('/')
    await expect(page.getByRole('status', { name: 'Live session' })).toBeVisible()

    const results = await runAx(page)
    expect(results.violations, JSON.stringify(results.violations, null, 2)).toEqual([])
  })

}
