import { afterEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, within } from '@testing-library/vue'
import { createPinia, setActivePinia } from 'pinia'

// Section 07's two rows answer to two different gates, and getting either
// backwards hides a control from the people who need it: close behavior is
// meaningless on macOS, and resetting a native window is meaningless in the
// browser build, where there is no window. IS_WAILS is a module-level const
// read at import time, so each case re-imports the component behind a fresh
// mock rather than trying to change it afterwards.

afterEach(() => {
  vi.clearAllMocks()
  vi.resetModules()
  vi.unstubAllGlobals()
})

async function renderWindowSection(platform: { mac: boolean, desktop: boolean }) {
  vi.doMock('@/platform', () => ({
    isMacOS: () => platform.mac,
    IS_WAILS: platform.desktop,
  }))
  setActivePinia(createPinia())
  const { default: SettingsWindow } = await import('@/components/settings/SettingsWindow.vue')
  const { useSettingsStore } = await import('@/stores/settings')
  const store = useSettingsStore()
  const resetWindowSize = vi.spyOn(store, 'resetWindowSize').mockResolvedValue(undefined)
  render(SettingsWindow)
  return { resetWindowSize }
}

const resetButton = () => screen.queryByRole('button', { name: /reset/i })
const closeToggle = () => screen.queryByRole('checkbox', { name: /quit recall when the window closes/i })

describe('Settings — Window', () => {
  it('offers the size reset in the desktop build', async () => {
    const { resetWindowSize } = await renderWindowSection({ mac: false, desktop: true })
    const button = resetButton()
    expect(button).not.toBeNull()

    button!.click()
    expect(resetWindowSize).toHaveBeenCalledTimes(1)
  })

  it('hides the size reset in the browser build, where there is no window', async () => {
    await renderWindowSection({ mac: false, desktop: false })
    expect(resetButton()).toBeNull()
    // The close-behavior row is a separate question and still belongs here.
    expect(closeToggle()).not.toBeNull()
  })

  it('keeps the size reset on macOS, where only close behavior does not apply', async () => {
    await renderWindowSection({ mac: true, desktop: true })
    expect(resetButton()).not.toBeNull()
    expect(closeToggle()).toBeNull()
  })

  it('renders nothing when neither row applies', async () => {
    await renderWindowSection({ mac: true, desktop: false })
    expect(screen.queryByRole('heading', { name: /desktop/i })).toBeNull()
  })
})

// The new-match hotkey row renders wherever the section does: in the browser
// build it still shows the setting, and says the hotkey needs the desktop app.
async function renderHotkeyRow(status: Record<string, string>) {
  vi.doMock('@/platform', () => ({ isMacOS: () => false, IS_WAILS: true }))
  setActivePinia(createPinia())
  const { setApiBacking } = await import('@/api-client')
  const setCaptureHotkey = vi.fn((accelerator: string) => Promise.resolve({ ...status, accelerator }))
  setApiBacking({
    GetCaptureHotkey: vi.fn(() => Promise.resolve(status)),
    SetCaptureHotkey: setCaptureHotkey,
  })
  const { default: SettingsWindow } = await import('@/components/settings/SettingsWindow.vue')
  render(SettingsWindow)
  await screen.findByText(status.accelerator || 'Off')
  return { setCaptureHotkey }
}

const ACTIVE = { accelerator: 'Alt+F7', default: 'Alt+F7', state: 'active' }

describe('Settings — new-match hotkey', () => {
  it('shows the bound key and that it is listening', async () => {
    await renderHotkeyRow(ACTIVE)
    expect(screen.getByText(/listening, even while the game has focus/i)).toBeTruthy()
  })

  it('rebinds to the next complete combination pressed', async () => {
    const { setCaptureHotkey } = await renderHotkeyRow(ACTIVE)
    await fireEvent.click(screen.getByRole('button', { name: 'Rebind…' }))
    const recorder = screen.getByRole('button', { name: /press the new hotkey/i })
    await fireEvent.keyDown(recorder, { code: 'ControlLeft', key: 'Control', ctrlKey: true })
    expect(setCaptureHotkey).not.toHaveBeenCalled()
    await fireEvent.keyDown(recorder, { code: 'F8', key: 'F8', ctrlKey: true, shiftKey: true })
    expect(setCaptureHotkey).toHaveBeenCalledWith('Ctrl+Shift+F8')
    expect(await screen.findByText('Ctrl+Shift+F8')).toBeTruthy()
  })

  it('refuses a bare letter and keeps recording', async () => {
    const { setCaptureHotkey } = await renderHotkeyRow(ACTIVE)
    await fireEvent.click(screen.getByRole('button', { name: 'Rebind…' }))
    await fireEvent.keyDown(screen.getByRole('button', { name: /press the new hotkey/i }), { code: 'KeyQ', key: 'q' })
    expect(setCaptureHotkey).not.toHaveBeenCalled()
    expect(screen.getByText(/needs ctrl or alt/i)).toBeTruthy()
    expect(screen.getByRole('button', { name: /press the new hotkey/i })).toBeTruthy()
  })

  it('turns the hotkey off', async () => {
    const { setCaptureHotkey } = await renderHotkeyRow(ACTIVE)
    await fireEvent.click(screen.getByRole('button', { name: 'Turn off' }))
    expect(setCaptureHotkey).toHaveBeenCalledWith('')
  })

  it('says when another app owns the combination', async () => {
    await renderHotkeyRow({ ...ACTIVE, state: 'conflict' })
    expect(screen.getByText(/another app already uses this combination/i)).toBeTruthy()
  })
})

// Where the current-match checklist shows. The choice only exists where a
// pop-out window can open, so the browser build never offers it.
async function renderTrackerRow(windowSupported: boolean) {
  vi.doMock('@/platform', () => ({ isMacOS: () => false, IS_WAILS: true }))
  setActivePinia(createPinia())
  const { setApiBacking } = await import('@/api-client')
  const setCaptureTracker = vi.fn((placement: string) => Promise.resolve({ placement, window_supported: true }))
  setApiBacking({
    GetCaptureHotkey: vi.fn(() => Promise.resolve(ACTIVE)),
    GetCaptureTracker: vi.fn(() => Promise.resolve({ placement: 'masthead', window_supported: windowSupported })),
    SetCaptureTracker: setCaptureTracker,
  })
  const { default: SettingsWindow } = await import('@/components/settings/SettingsWindow.vue')
  render(SettingsWindow)
  await screen.findByText('Alt+F7')
  return { setCaptureTracker }
}

describe('Settings — capture checklist placement', () => {
  it('defaults to the main window and can move to a pop-out', async () => {
    const { setCaptureTracker } = await renderTrackerRow(true)
    const group = await screen.findByRole('radiogroup', { name: /capture checklist/i })
    const mainWindow = await within(group).findByRole('radio', { name: /main window/i })
    await vi.waitFor(() => { expect(mainWindow.getAttribute('aria-checked')).toBe('true') })
    await fireEvent.click(within(group).getByRole('radio', { name: /pop-out window/i }))
    expect(setCaptureTracker).toHaveBeenCalledWith('window')
  })

  it('is not offered where no pop-out can open', async () => {
    await renderTrackerRow(false)
    await new Promise(r => setTimeout(r, 0))
    expect(screen.queryByRole('radiogroup', { name: /capture checklist/i })).toBeNull()
  })
})
