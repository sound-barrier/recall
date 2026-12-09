import { afterEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/vue'
import { createPinia, setActivePinia } from 'pinia'

import type { CaptureChecklist } from '@/api-client'

const playChime = vi.fn()
vi.mock('@/composables/ingest/captureChime', () => ({ playChime }))

const listeners: Record<string, (data: unknown) => void> = {}

afterEach(() => {
  vi.clearAllMocks()
  vi.resetModules()
})

async function renderTracker(checklist: CaptureChecklist) {
  setActivePinia(createPinia())
  const apiClient = await import('@/api-client')
  const getChecklist = vi.fn(() => Promise.resolve(checklist))
  const markNewMatch = vi.fn(() => Promise.resolve({ marked_at: '2026-12-09T20:31:00' }))
  apiClient.setApiBacking({
    GetCaptureChecklist: getChecklist,
    GetCaptureHotkey: vi.fn(() => Promise.resolve({ accelerator: 'Alt+F7', default: 'Alt+F7', state: 'active' })),
    MarkNewMatch: markNewMatch,
    EventsOn: vi.fn((name: string, cb: (data: unknown) => void) => { listeners[name] = cb }),
    EventsOff: vi.fn(),
  })
  const { default: TrackerApp } = await import('@/components/tracker/TrackerApp.vue')
  render(TrackerApp)
  return { getChecklist, markNewMatch }
}

const EMPTY = { summary: false, teams: false, personal: 0, rank: false }

describe('TrackerApp — the pop-out match tracker', () => {
  it('shows the current match and its screens', async () => {
    await renderTracker({ match_key: 'match-a', screens: { summary: true, teams: false, personal: 1, rank: false } })
    const list = await screen.findByRole('list', { name: /current match screens/i })
    await vi.waitFor(() => { expect(list.textContent).toMatch(/Summary\s*captured/) })
    expect(list.textContent).toMatch(/Teams\s*not captured/)
    expect(screen.getByRole('button', { name: /new match/i })).toBeTruthy()
    expect(await screen.findByText('Alt+F7')).toBeTruthy()
  })

  it('marks a new match from the window', async () => {
    const { markNewMatch } = await renderTracker({ screens: EMPTY })
    await fireEvent.click(await screen.findByRole('button', { name: /new match/i }))
    expect(markNewMatch).toHaveBeenCalledTimes(1)
  })

  it('chimes and refreshes when the in-game hotkey marks a match', async () => {
    const { getChecklist } = await renderTracker({ screens: EMPTY })
    await screen.findByRole('list', { name: /current match screens/i })
    const before = getChecklist.mock.calls.length
    listeners['match-marked']?.({ marked_at: '2026-12-09T20:40:00' })
    expect(playChime).toHaveBeenCalledWith('marked')
    await vi.waitFor(() => { expect(getChecklist.mock.calls.length).toBeGreaterThan(before) })
  })

  it('refreshes when a parse finishes', async () => {
    const { getChecklist } = await renderTracker({ screens: EMPTY })
    await screen.findByRole('list', { name: /current match screens/i })
    const before = getChecklist.mock.calls.length
    listeners['run-finished']?.({ run_kind: 'watch' })
    await vi.waitFor(() => { expect(getChecklist.mock.calls.length).toBeGreaterThan(before) })
  })
})
