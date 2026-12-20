// The same stream, watched by two different clocks. A drawing of the two runs on the page, not a
// recording. The stream is the one fakeclaude's "slow" scenario sends: 27 words spread over 4 s
// (about 0.15 s apart); the animation shows it at a quarter of that speed. Each scene is a pure
// function of seconds.
export const WORDS = 27
export const end = 24

const at = (t: number, lines: [number, string][]) => lines.findLast(l => l[0] <= t)![1]
const clamp = (x: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, x))

export type Frame = {
  a: { words: number; dead: boolean; bar: number; clock: string }
  b: { words: number; bar: number; clock: string; done: boolean }
  say: string
}

export function frame(t: number): Frame {
  const s = clamp((t - 1) / 4, 0, 4) // seconds of stream
  const gap = 4 / WORDS // seconds between two words
  const sent = Math.min(WORDS, Math.floor(s / gap)) // words the server has sent
  const dead = s >= 1
  const aWords = dead ? Math.floor(1 / gap) : sent
  const aClock = Math.min(s, 1)
  const quiet = s - sent * gap // seconds since the last word
  return {
    a: { words: aWords, dead, bar: aClock, clock: `${aClock.toFixed(1)} s of 1.0 s` },
    b: { words: sent, bar: sent >= WORDS ? 0 : quiet, clock: sent >= WORDS ? 'stream over' : `${quiet.toFixed(2)} s of 1.0 s quiet`, done: sent >= WORDS },
    say: at(t, [
      [0, 'Same server, same stream: a word every so often, four seconds in all. Two clients, two kinds of clock.'],
      [2.5, 'The first clock started when the request did. Nothing resets it.'],
      [5.2, 'One second in, it fires, in the middle of a healthy stream. Everything after this is never read.'],
      [8, 'The second clock only counts silence, and every word resets it. Look how little of it ever fills.'],
      [17.2, 'The stream ends by itself. All the words, from the same server.'],
    ]),
  }
}

export const alt =
  'Two lanes watch the same stream of 27 words. The upper one has a single timer for the whole call; it runs out after one second and the lane stops with 6 words. The lower one has a watchdog that only measures the quiet between words; every word resets it, so it never fills, and all 27 words arrive.'
