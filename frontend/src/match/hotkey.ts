// The new-match hotkey as the server spells it (HotkeyAccelerator in
// api/openapi.yaml): Ctrl, Alt, Shift in that order, then the key. Built from
// the physical key (`code`), so a keyboard layout or a held Shift cannot turn
// the 7 the player pressed into an &.

export type HotkeyPress = Pick<KeyboardEvent, 'code' | 'ctrlKey' | 'altKey' | 'shiftKey' | 'metaKey'>

export type HotkeyReading =
  | { ok: true; accelerator: string }
  // incomplete: only modifiers so far. needs-modifier: a letter or digit with
  // no Ctrl or Alt. unsupported: a key or modifier the hotkey cannot use.
  | { ok: false; reason: 'incomplete' | 'needs-modifier' | 'unsupported' }

const MODIFIER_CODES = /^(Control|Alt|Shift|Meta|OS)(Left|Right)?$/
const FUNCTION_KEY = /^F([1-9]|1[0-9]|2[0-4])$/

function keyName(code: string): string | null {
  if (FUNCTION_KEY.test(code)) return code
  const letter = /^Key([A-Z])$/.exec(code)
  if (letter) return letter[1] ?? null
  const digit = /^Digit([0-9])$/.exec(code)
  return digit ? (digit[1] ?? null) : null
}

export function hotkeyFromKeydown(e: HotkeyPress): HotkeyReading {
  if (MODIFIER_CODES.test(e.code)) return { ok: false, reason: 'incomplete' }
  const key = keyName(e.code)
  if (key === null || e.metaKey) return { ok: false, reason: 'unsupported' }
  if (!FUNCTION_KEY.test(key) && !e.ctrlKey && !e.altKey) return { ok: false, reason: 'needs-modifier' }
  const held = [e.ctrlKey && 'Ctrl', e.altKey && 'Alt', e.shiftKey && 'Shift'].filter(Boolean)
  return { ok: true, accelerator: [...held, key].join('+') }
}
