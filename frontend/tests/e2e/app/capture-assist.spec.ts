/**
 * Capture-assist E2E: the masthead's "New match" strip and the Settings row
 * for the in-game hotkey that presses the same marker.
 *
 * The watcher state and the event stream are mocked (the e2e server has no
 * screenshots folder to watch); the marker, the checklist and the hotkey
 * setting go to the real server, so the Go side answers for itself.
 */
import type { Page, Route } from '@playwright/test'

import { test, expect } from '../_fixtures'
import { emitSSEEvent, installSSEMock } from '../_session-sse'
import { reset } from '../_real-server'

async function watching(page: Page) {
  await page.route('**/api/v1/settings/watcher', async (route: Route) => {
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ enabled: true, watch_state: 'watching' }),
    })
  })
}

test.describe('capture assist', () => {
  test.beforeEach(async ({ request }) => {
    await reset(request)
    expect((await request.delete('/api/v1/settings/capture-hotkey')).status()).toBe(200)
  })

  test('the masthead marks a new match and waits for its screenshots', async ({ page }) => {
    await installSSEMock(page)
    await watching(page)
    await page.goto('/')

    const strip = page.getByRole('group', { name: 'Current match captures' })
    await expect(strip).toBeVisible()
    await expect(strip.getByText('waiting for screenshots')).toHaveCount(0)

    await strip.getByRole('button', { name: /new match/i }).click()
    await expect(strip.getByText('waiting for screenshots')).toBeVisible()
  })

  test('a hotkey press elsewhere refreshes the checklist', async ({ page, request }) => {
    await installSSEMock(page)
    await watching(page)
    await page.goto('/')
    const strip = page.getByRole('group', { name: 'Current match captures' })
    await expect(strip).toBeVisible()

    // The press happened outside this window: only the event says so.
    const marked = await request.post('/api/v1/match-markers')
    expect(marked.status()).toBe(201)
    await emitSSEEvent(page, 'match-marked', await marked.json())
    await expect(strip.getByText('waiting for screenshots')).toBeVisible()
  })

  test('no strip while the watcher is off', async ({ page }) => {
    await page.goto('/')
    await expect(page.getByRole('tab', { name: /^Matches/ })).toBeVisible()
    await expect(page.getByRole('group', { name: 'Current match captures' })).toHaveCount(0)
  })

  test('the hotkey rebinds from a key press, persists, and resets', async ({ page }) => {
    await page.goto('/')
    await page.getByRole('tab', { name: 'Settings' }).click()

    const row = page.getByTestId('capture-hotkey-row')
    const value = row.getByTestId('capture-hotkey-value')
    await expect(value).toHaveText('Alt+F7')
    // The e2e server is the browser build: no desktop to listen on.
    await expect(row.getByText(/desktop app only/i)).toBeVisible()

    await row.getByRole('button', { name: 'Rebind…' }).click()
    await page.keyboard.press('Control+Shift+F8')
    await expect(value).toHaveText('Ctrl+Shift+F8')

    await page.reload()
    await page.getByRole('tab', { name: 'Settings' }).click()
    await expect(value).toHaveText('Ctrl+Shift+F8')

    await row.getByRole('button', { name: 'Reset' }).click()
    await expect(value).toHaveText('Alt+F7')
  })

  test('a bare letter is refused and Escape cancels', async ({ page }) => {
    await page.goto('/')
    await page.getByRole('tab', { name: 'Settings' }).click()
    const row = page.getByTestId('capture-hotkey-row')

    await row.getByRole('button', { name: 'Rebind…' }).click()
    await page.keyboard.press('q')
    await expect(row.getByText(/needs ctrl or alt/i)).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(row.getByTestId('capture-hotkey-value')).toHaveText('Alt+F7')
  })
})
