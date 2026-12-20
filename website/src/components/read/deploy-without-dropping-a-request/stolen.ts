// How one deploy loses one request: the listening socket is flipped to blocking while v1 is
// still accepting. A pure function from seconds to what's on screen.
type Look = 'off' | 'ok' | 'wait' | 'bad'
export type Frame = {
  v1: { look: Look; text: string; code: string }
  v2: { look: Look; text: string }
  mode: { blocking: boolean }
  // the one order we follow: null until it exists, then how far along it is
  order: { p: number; bad: boolean; text: string } | null
  hung: number
  say: string
}

const clamp = (x: number) => Math.min(1, Math.max(0, x))
const ease = (x: number) => (x < 0.5 ? 2 * x * x : 1 - Math.pow(-2 * x + 2, 2) / 2)
const at = <T>(t: number, lines: [number, T][]) => lines.findLast(l => l[0] <= t)![1]

export function frame(t: number): Frame {
  const CLICK = 27, IN = 30.2, HANG = 33.5
  return {
    v1: at<Frame['v1']>(t, [
      [0, { look: 'ok', code: 'ln.Accept()', text: 'nobody yet? fine, I’ll check back' }],
      [12, { look: 'bad', code: 'ln.Accept()', text: 'nobody yet? then I sleep here until somebody comes' }],
      [22.5, { look: 'bad', code: 'srv.Shutdown()', text: 'trying to close the listener, but still asleep in Accept' }],
      [IN, { look: 'wait', code: 'srv.Shutdown()', text: 'awake! and holding a new connection' }],
      [HANG, { look: 'bad', code: 'srv.Shutdown()', text: 'I’m shutting down, so I hang up on it' }],
    ]),
    v2: at<Frame['v2']>(t, [
      [0, { look: 'off', text: 'not started' }],
      [6, { look: 'wait', text: 'booting…' }],
      [17.5, { look: 'ok', text: 'ready!' }],
    ]),
    mode: { blocking: t >= 7.2 && t < 17.5 },
    order: t < CLICK ? null
      : { p: ease(clamp((t - CLICK) / (IN - CLICK))), bad: t >= HANG, text: t >= HANG ? 'hung up on' : 'one order' },
    hung: t >= HANG ? 1 : 0,
    say: at(t, [
      [0, 'v1 is serving. When nobody is in the queue, Accept is told “nobody yet” and v1 gets on with other things.'],
      [6, 'Deploy. v1 copies the socket and starts v2 with it, and the socket flips to blocking. For both of them.'],
      [12, 'v1 is still serving while it waits for v2. The next time its queue is empty, Accept puts it to sleep.'],
      [17.5, 'v2 comes up and puts the socket back to non-blocking. Too late for v1. It’s already asleep.'],
      [22.5, 'v2 said ready, so v1 calls Shutdown. But only a new connection can wake v1 up.'],
      [CLICK, 'Somebody clicks Buy, and they’re the one who wakes it up.'],
      [HANG, 'v1 is shutting down, so it hangs up on them. One order, every single deploy.'],
    ]),
  }
}

export const END = 40
export const alt = 'An animation. Version 1 is accepting connections on a non-blocking socket. A deploy starts version 2 with a copy of the socket, which flips the shared socket to blocking, and version 1 falls asleep inside Accept. Version 2 becomes ready and version 1 calls Shutdown, but it stays asleep. The next order to arrive wakes version 1 up, is accepted by it, and is hung up on because version 1 is shutting down.'
