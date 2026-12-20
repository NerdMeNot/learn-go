// The injected clock: two clocks, and one timer that is wired to the wrong one.
export type Frame = {
  wall: string
  ours: string
  wire: -1 | 0 | 1 | 2 // which line of code we are looking at
  waiting: number // 0 to 1: the ten real seconds
  verdict: string
  say: string
}

const at = <T>(t: number, lines: [number, T][]) => lines.findLast(l => l[0] <= t)![1]
const clamp = (x: number) => Math.min(1, Math.max(0, x))

export function frame(t: number): Frame {
  const real = clamp((t - 19.5) / 10)
  const day = t < 5.5 ? 0 : Math.round(27 * clamp((t - 5.5) / 1.5))
  return {
    wall: `${Math.floor(real * 10)}s`,
    ours: t < 13 ? `day ${day}, 00:00:00` : 'day 27, 00:00:10',
    wire: at<Frame['wire']>(t, [[0, -1], [3.5, 0], [8.5, 1], [15.5, 2]]),
    waiting: real,
    verdict: t >= 30 ? 'PASS  (10.01s)' : '',
    say: at(t, [
      [0, 'We’ve got two clocks now. The one on the wall, and the one we made up.'],
      [3.5, 'Jump ours 27 days. Active reads our clock, so for Active it really is day 27.'],
      [8.5, 'The reminder is booked on our clock too, so it goes off. No waiting at all.'],
      [13, 'Last one. We move our clock ten seconds on, to make the mail server time out.'],
      [15.5, 'But context.WithTimeout never asked us what time it is. It’s plugged into the wall.'],
      [20.5, 'So we sit here for ten real seconds, next to a clock that says they’ve already happened.'],
      [30, 'It passes. It just costs ten seconds, every run, for ever.'],
    ]),
  }
}

export const end = 35
export const alt = 'An animation with two clocks: the real one and a fake one the test controls. Advancing the fake clock makes trial.Active and the reminder behave as if 27 days have passed, instantly. But context.WithTimeout is wired to the real clock, so after advancing the fake clock ten seconds the test still waits ten real seconds before it passes.'
