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
})
