import { describe, expect, it } from 'vitest'

import { hotkeyFromKeydown } from '@/match/capture/hotkey'

type Press = Partial<Pick<KeyboardEvent, 'code' | 'ctrlKey' | 'altKey' | 'shiftKey' | 'metaKey'>>
const press = (p: Press) => hotkeyFromKeydown({ code: '', ctrlKey: false, altKey: false, shiftKey: false, metaKey: false, ...p })

describe('hotkeyFromKeydown — a key press in the server\'s one spelling', () => {
  it('writes modifiers as Ctrl, Alt, Shift then the key', () => {
    expect(press({ code: 'F8', shiftKey: true, ctrlKey: true })).toEqual({ ok: true, accelerator: 'Ctrl+Shift+F8' })
    expect(press({ code: 'KeyM', altKey: true })).toEqual({ ok: true, accelerator: 'Alt+M' })
    expect(press({ code: 'Digit3', ctrlKey: true, altKey: true })).toEqual({ ok: true, accelerator: 'Ctrl+Alt+3' })
  })

  it('lets a function key stand alone', () => {
    expect(press({ code: 'F7' })).toEqual({ ok: true, accelerator: 'F7' })
  })

  it('waits while only modifiers are held', () => {
    expect(press({ code: 'AltLeft', altKey: true })).toEqual({ ok: false, reason: 'incomplete' })
  })

  it('refuses a letter that would be taken from every app', () => {
    expect(press({ code: 'KeyQ' })).toEqual({ ok: false, reason: 'needs-modifier' })
    expect(press({ code: 'KeyQ', shiftKey: true })).toEqual({ ok: false, reason: 'needs-modifier' })
  })

  it('refuses keys and modifiers Recall cannot bind', () => {
    expect(press({ code: 'Tab', altKey: true })).toEqual({ ok: false, reason: 'unsupported' })
    expect(press({ code: 'F7', metaKey: true })).toEqual({ ok: false, reason: 'unsupported' })
  })
})
