import { afterEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, within } from '@testing-library/vue'
import { createPinia, setActivePinia } from 'pinia'

import type { CaptureChecklist } from '@/api-client'

const playChime = vi.fn()
vi.mock('@/composables/ingest/captureChime', () => ({ playChime }))

afterEach(() => {
  vi.clearAllMocks()
  vi.resetModules()
})

const HOTKEY = { accelerator: 'Alt+F7', default: 'Alt+F7', state: 'active' }

async function renderStrip(checklist: CaptureChecklist, windowSupported = true) {
  setActivePinia(createPinia())
  const { setApiBacking } = await import('@/api-client')
  const markNewMatch = vi.fn(() => Promise.resolve({ marked_at: '2026-12-09T20:31:00' }))
  const setCaptureTracker = vi.fn(() => Promise.resolve({ placement: 'window', window_supported: true }))
  setApiBacking({
    GetCaptureChecklist: vi.fn(() => Promise.resolve(checklist)),
    GetCaptureHotkey: vi.fn(() => Promise.resolve(HOTKEY)),
    GetCaptureTracker: vi.fn(() => Promise.resolve({ placement: 'masthead', window_supported: windowSupported })),
    SetCaptureTracker: setCaptureTracker,
    MarkNewMatch: markNewMatch,
  })
  const { default: Strip } = await import('@/components/app/masthead/MastheadCaptureStrip.vue')
  render(Strip)
  const { getQueryClient } = await import('@/queries/client')
  const { qk } = await import('@/queries/keys')
  return { markNewMatch, setCaptureTracker, getQueryClient, qk }
}

const chip = (label: string) => within(screen.getByRole('group', { name: 'Current match captures' }))
  .getAllByRole('listitem')
  .find(item => item.textContent.startsWith(label))!

describe('MastheadCaptureStrip', () => {
  it('lists which screens the current match has', async () => {
    await renderStrip({ match_key: 'match-a', screens: { summary: true, teams: false, personal: 2, rank: false } })
    await screen.findByText('×2')
    expect(chip('Summary').textContent).toMatch(/captured/)
    expect(chip('Teams').textContent).toMatch(/not captured/)
    expect(chip('Personal').textContent).toMatch(/×2/)
    expect(chip('Rank').textContent).toMatch(/competitive only/)
  })

  it('says it is waiting once a new match is marked', async () => {
    await renderStrip({ marked_at: '2026-12-09T20:31:00', screens: { summary: false, teams: false, personal: 0, rank: false } })
    expect(await screen.findByText('waiting for screenshots')).toBeTruthy()
  })

  it('marks a new match, naming the in-game hotkey', async () => {
    const { markNewMatch } = await renderStrip({ screens: { summary: false, teams: false, personal: 0, rank: false } })
    const button = await screen.findByRole('button', { name: /new match/i })
    await screen.findByText('Alt+F7')
    expect(button.getAttribute('title')).toMatch(/Alt\+F7 in game/)
    await fireEvent.click(button)
    expect(markNewMatch).toHaveBeenCalledTimes(1)
  })

  it('chimes when a parse adds a screen to the same match, not when the match changes', async () => {
    const { getQueryClient, qk } = await renderStrip({ match_key: 'match-a', screens: { summary: true, teams: false, personal: 0, rank: false } })
    await screen.findByText('Summary')
    const set = (c: CaptureChecklist) => getQueryClient().setQueryData(qk.captureChecklist, c)

    set({ match_key: 'match-a', screens: { summary: true, teams: true, personal: 0, rank: false } })
    await vi.waitFor(() => { expect(playChime).toHaveBeenCalledWith('captured') })

    playChime.mockClear()
    set({ match_key: 'match-b', screens: { summary: true, teams: true, personal: 1, rank: false } })
    await new Promise(r => setTimeout(r, 0))
    expect(playChime).not.toHaveBeenCalled()
  })

  it('pops the checklist out into its own window for a second screen', async () => {
    const { setCaptureTracker } = await renderStrip({ screens: { summary: false, teams: false, personal: 0, rank: false } })
    await fireEvent.click(await screen.findByRole('button', { name: /pop out/i }))
    expect(setCaptureTracker).toHaveBeenCalledWith('window')
  })

  it('offers no pop-out where there is no desktop to open one on', async () => {
    await renderStrip({ screens: { summary: false, teams: false, personal: 0, rank: false } }, false)
    await screen.findByRole('button', { name: /new match/i })
    await new Promise(r => setTimeout(r, 0))
    expect(screen.queryByRole('button', { name: /pop out/i })).toBeNull()
  })
})
