// The capture aids' audible confirmation. The player is in the game when it
// matters, with Recall out of sight, so a short tone is the only feedback
// that reaches them: a rising pair when a new match is marked, a single
// note when a screenshot of the current match has been read.

export type ChimeKind = 'marked' | 'captured'

const TONES_HZ: Record<ChimeKind, number[]> = {
  marked: [660, 880],
  captured: [880],
}
const TONE_SECONDS = 0.09
const VOLUME = 0.08

let context: AudioContext | null = null

function audio(): AudioContext | null {
  if (context) return context
  if (typeof window === 'undefined' || typeof window.AudioContext !== 'function') return null
  context = new window.AudioContext()
  return context
}

function tone(ctx: AudioContext, hz: number, startAt: number): void {
  const osc = ctx.createOscillator()
  const gain = ctx.createGain()
  osc.frequency.value = hz
  gain.gain.setValueAtTime(VOLUME, startAt)
  gain.gain.exponentialRampToValueAtTime(0.0001, startAt + TONE_SECONDS)
  osc.connect(gain).connect(ctx.destination)
  osc.start(startAt)
  osc.stop(startAt + TONE_SECONDS)
}

/** Plays the chime. Silent where the page has no audio (tests, a blocked autoplay). */
export function playChime(kind: ChimeKind): void {
  const ctx = audio()
  if (!ctx) return
  void ctx.resume().catch(() => undefined)
  TONES_HZ[kind].forEach((hz, i) => { tone(ctx, hz, ctx.currentTime + i * TONE_SECONDS) })
}
