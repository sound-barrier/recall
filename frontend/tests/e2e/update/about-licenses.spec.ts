/**
 * About → Open-source licenses: the notices for every third-party component
 * the app ships with, read from the real server's embedded list (only the
 * update check is mocked, so the dialog makes no GitHub call).
 */
import type { Route } from '@playwright/test'

import { test, expect } from '../_fixtures'
import { openAbout } from '../_menu'

test.beforeEach(async ({ page }) => {
  await page.route('**/api/v1/system/update', async (route: Route) => {
    await route.fulfill({
      status: 200, contentType: 'application/json',
      body: JSON.stringify({
        checked: true, dev_build: true, available: false, latest: '',
        game_data: { commit_sha: '', applied_commit: '', has_update: false },
      }),
    })
  })
})

test.describe('About — open-source licenses', () => {
  test('lists shipped components with their license and full text', async ({ page }) => {
    await page.goto('/')
    await openAbout(page)

    await page.getByRole('button', { name: 'Open-source licenses' }).click()

    const list = page.getByRole('list', { name: 'Open-source licenses' })
    await expect(list).toBeVisible()
    // Each component is a <details> whose summary reads "<name> <version> <license>".
    const component = (name: string) =>
      list.getByRole('group').filter({ has: page.getByText(name, { exact: true }) })
    const sqlite = component('modernc.org/sqlite')
    await expect(sqlite).toContainText('BSD-3-Clause')
    await expect(component('vue')).toContainText('MIT')

    await sqlite.getByText('modernc.org/sqlite').click()
    await expect(sqlite).toContainText('Redistribution and use in source and binary forms')
  })

  test('links the exact source of each bundled Tesseract library, with the written offer', async ({ page, context }) => {
    // The link is followed only as far as the popup's URL.
    await context.route('https://repo.msys2.org/**', async (route: Route) => { await route.fulfill({ status: 200, body: '' }) })
    await page.goto('/')
    await openAbout(page)
    await page.getByRole('button', { name: 'Open-source licenses' }).click()

    const list = page.getByRole('list', { name: 'Open-source licenses' })
    const component = (name: string) =>
      list.getByRole('group').filter({ has: page.getByText(name, { exact: true }) })
    await expect(component('tesseract-ocr')).toContainText('Apache-2.0')
    await expect(page.getByText(/entitle you to their complete corresponding source code/)).toBeVisible()

    const jbig = component('jbigkit')
    await expect(jbig).toContainText('GPL-2.0-or-later')
    await jbig.getByText('jbigkit', { exact: true }).click()
    const popup = page.waitForEvent('popup')
    await jbig.getByRole('button', { name: 'Source ↗' }).click()
    expect((await popup).url()).toMatch(/^https:\/\/repo\.msys2\.org\/mingw\/sources\/mingw-w64-jbigkit-[\d.-]+\.src\.tar\.zst$/)
  })
})
