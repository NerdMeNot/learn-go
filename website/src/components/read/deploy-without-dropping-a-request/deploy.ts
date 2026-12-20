// One deploy, seen from the orders' point of view, with two endings: a plain restart and the
// finished handover. A pure function from seconds to what's on screen. The totals are the ones
// the runs printed (sessions `naive` and `final`); the dots and the slots are drawn.
export type Kind = 'restart' | 'handover'
type State = 'off' | 'booting' | 'serving' | 'finishing' | 'gone' | 'dead'
type Server = { state: State; text: string; slots: number[] }
// Slots: 0 empty, 1 an order being handled, 2 charged and dropped, 3 the slow one, 4 the slow one, dropped.
// Dots: 1 on its way, 2 let in, 3 refused.
export type Frame = {
  v1: Server
  v2: Server
  door: { open: boolean; text: string }
  dots: { x: number; s: number }[]
  counts: [number, number, number]
  say: string
}

export const SLOTS = 12
export const DOTS = 9
const SLOW = 5

const clamp = (x: number) => Math.min(1, Math.max(0, x))
const at = <T>(t: number, lines: [number, T][]) => lines.findLast(l => l[0] <= t)![1]
const lerp = (t: number, from: number, to: number, a: number, b: number) =>
  Math.round(a + (b - a) * clamp((t - from) / (to - from)))

// Orders being handled: each slot fills and empties on its own rhythm.
function working(t: number, from: number, until: number, slow: boolean, slowUntil: number) {
  return Array.from({ length: SLOTS }, (_, i) => {
    if (slow && i === SLOW) return t < slowUntil ? 3 : 0
    const period = 2.3 + (i % 5) * 0.31, start = from + ((i * 0.618) % 1) * 1.6
    if (t < start) return 0
    const k = Math.floor((t - start) / period), begun = start + k * period
    if (begun >= until) return 0
    return (t - begun) / period < 0.78 ? 1 : 0
  })
}

function dots(t: number, open: (arrives: number) => boolean) {
  const speed = 0.3
  return Array.from({ length: DOTS }, (_, i) => {
    const x = (t * speed + i / DOTS) % 1
    const arrives = t + (0.86 - x) / speed
    return { x, s: x < 0.86 ? 1 : open(arrives) ? 2 : 3 }
  })
}

function restart(t: number): Frame {
  const KILL = 7, UP = 15.5
  const open = (a: number) => a < KILL || a >= UP
  const held = working(KILL - 0.01, 0, KILL, true, 99).map((s, i) => (i === SLOW ? 4 : s || i % 3 ? 2 : 0))
  const v1: Server = t < KILL
    ? { state: 'serving', text: 'serving', slots: working(t, -3, KILL, t > 3, 99) }
    : { state: 'dead', text: 'killed', slots: held }
  const v2: Server = t < KILL + 0.8
    ? { state: 'off', text: 'not started', slots: Array(SLOTS).fill(0) }
    : t < UP
      ? { state: 'booting', text: 'booting…', slots: Array(SLOTS).fill(0) }
      : { state: 'serving', text: 'serving', slots: working(t, UP, 999, false, 0) }
  return {
    v1, v2,
    door: open(t) ? { open: true, text: 'listening' } : { open: false, text: 'nobody listening' },
    dots: dots(t, open),
    counts: [t < KILL ? lerp(t, 0, KILL, 0, 301) : lerp(t, UP, 23, 301, 639), lerp(t, KILL, UP, 0, 130), t < KILL ? 0 : 31],
    say: at(t, [
      [0, 'Orders are coming in and v1 is handling them. The striped one is the slow one.'],
      [KILL, "Deploy. v1 gets a SIGTERM. It has no plan for one, so it stops existing."],
      [10.8, "Everyone it was halfway through helping has been charged, and will never hear back."],
      [UP, "For all that time nobody was listening, so new orders were refused. Now v2 is up."],
      [23, 'Everything looks normal again. 161 orders failed, and none of it is in the logs.'],
    ]),
  }
}

function handover(t: number): Frame {
  const DEPLOY = 7, READY = 14, SLOW_DONE = 21.5
  const v1: Server = t < READY
    ? { state: 'serving', text: t < DEPLOY ? 'serving' : 'still serving, waiting to hear from v2', slots: working(t, -3, READY, t > 3 && t < SLOW_DONE, SLOW_DONE) }
    : t < SLOW_DONE + 0.8
      ? { state: 'finishing', text: 'finishing the orders it has', slots: working(t, -3, READY, true, SLOW_DONE) }
      : { state: 'gone', text: 'all finished. bye!', slots: Array(SLOTS).fill(0) }
  const v2: Server = t < DEPLOY
    ? { state: 'off', text: 'not started', slots: Array(SLOTS).fill(0) }
    : t < READY
      ? { state: 'booting', text: 'booting…', slots: Array(SLOTS).fill(0) }
      : { state: 'serving', text: t < READY + 3 ? 'ready!' : 'serving', slots: working(t, READY, 999, false, 0) }
  return {
    v1, v2,
    door: { open: true, text: 'listening' },
    dots: dots(t, () => true),
    counts: [lerp(t, 0, SLOW_DONE, 0, 431), lerp(t, READY + 1.5, 26, 0, 369), 0],
    say: at(t, [
      [0, 'Same orders, same slow one, v1 handling them.'],
      [DEPLOY, "Deploy. v1 starts v2 and hands it the socket, and then carries on working."],
      [READY, "v2 booted, and said so. Only now does v1 step back. New orders go to v2."],
      [18, "v1 isn't taking anything new. It's finishing what it already has, including the slow one."],
      [SLOW_DONE + 0.8, "That was its last order. It says bye and leaves."],
      [26, '800 orders, two versions of the server, nobody dropped.'],
    ]),
  }
}

export const scenes: Record<Kind, { end: number; frame: (t: number) => Frame; labels: [string, string, string]; alt: string }> = {
  restart: {
    end: 29, frame: restart, labels: ['answered', 'connection refused', 'charged, no answer'],
    alt: 'An animation. Version 1 is handling orders when it is killed: the 31 it was halfway through have been charged and get no answer. While version 2 boots nobody is listening, and 130 new orders are refused. Then version 2 serves the rest.',
  },
  handover: {
    end: 31, frame: handover, labels: ['answered by v1', 'answered by v2', 'failed'],
    alt: 'An animation. Version 1 keeps handling orders while version 2 boots. Once version 2 says it is ready, new orders go to it, and version 1 finishes the orders it already has, including the slow one, before it leaves. All 800 orders are answered and none fail.',
  },
}
