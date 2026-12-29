/**
 * Engine row description shows only the host OS's install paths.
 *
 * User-reported confusion: the prior copy listed install paths for
 * every supported OS in one paragraph ("On macOS … apt installs to
 * /usr/bin … Windows installers put it in Program Files"). A non-
 * technical user reading this on their own machine had no signal
 * for which path to follow. Fix: surface only the platform-matching
 * paragraph, driven by tesseractStatus.platform (server-side
 * runtime.GOOS passthrough).
 *
 * Spec mocks the tesseract status endpoint per case so the e2e
 * doesn't depend on the platform the CI runner is actually on.
 *
 * Windows is the exception: Recall always runs the Tesseract its installer
 * bundles there, so the row names that engine and offers no way to change it.
 */
import type { Route } from '@playwright/test'

import { test, expect } from '../_fixtures'

type Platform = 'darwin' | 'linux' | 'windows' | 'plan9'

async function mockTesseract(page: import('@playwright/test').Page, platform: Platform) {
  await page.route('**/api/v1/settings/tesseract', async (route: Route) => {
    if (route.request().method() !== 'GET') {
      await route.continue()
      return
    }
    await route.fulfill({
      status: 200, contentType: 'application/json',
      body: JSON.stringify({
        path: '/configured/tesseract',
        found: true,
        version: '5.5.0',
        supported: true,
        error: '',
        default: '/configured/tesseract',
        platform,
        bundled: platform === 'windows',
      }),
    })
  })
}

test.describe('settings — Engine description per OS', () => {
  test('darwin renders only the Homebrew paths', async ({ page }) => {
    await mockTesseract(page, 'darwin')
    await page.goto('/')
    await page.getByRole('tab', { name: 'Settings' }).click()

    const desc = page.locator('.engine-row .setting-desc')
    await expect(desc).toContainText('/opt/homebrew/bin')
    await expect(desc).toContainText('/usr/local/bin')
    await expect(desc).not.toContainText('Program Files')
    await expect(desc).not.toContainText('apt installs')
  })

  test('linux renders only the apt path', async ({ page }) => {
    await mockTesseract(page, 'linux')
    await page.goto('/')
    await page.getByRole('tab', { name: 'Settings' }).click()

    const desc = page.locator('.engine-row .setting-desc')
    await expect(desc).toContainText('/usr/bin')
    await expect(desc).not.toContainText('Program Files')
    await expect(desc).not.toContainText('Homebrew')
  })

  test('windows names the bundled engine and offers no way to change it', async ({ page }) => {
    await mockTesseract(page, 'windows')
    await page.goto('/')
    await page.getByRole('tab', { name: 'Settings' }).click()

    const row = page.locator('.engine-row')
    await expect(row.locator('.setting-desc')).toContainText('Recall installs its own copy of Tesseract')
    await expect(row.locator('.setting-desc')).not.toContainText('Program Files')
    await expect(row).toContainText('Bundled')
    await expect(row).toContainText('v5.5.0')
    for (const name of [/^Detect/, /^Change Binary/, /^Reset/]) {
      await expect(row.getByRole('button', { name })).toHaveCount(0)
    }
  })

  test('unknown platform falls back to just the lead sentence', async ({ page }) => {
    await mockTesseract(page, 'plan9')
    await page.goto('/')
    await page.getByRole('tab', { name: 'Settings' }).click()

    const desc = page.locator('.engine-row .setting-desc')
    // Lead sentence stays so the row doesn't look broken.
    await expect(desc).toContainText('Tesseract')
    await expect(desc).toContainText('Overwatch screenshots')
    // No OS-specific paths leak through.
    await expect(desc).not.toContainText('Program Files')
    await expect(desc).not.toContainText('Homebrew')
    await expect(desc).not.toContainText('/usr/bin')
  })
})
