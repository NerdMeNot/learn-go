// How a bubble keeps time: the clock is frozen while anybody is awake, and jumps to the next
// alarm the moment everybody is asleep.
export type Frame = {
  day: number // 1 to 31: January 2000
  alarm: boolean
  test: { state: 'awake' | 'sleep'; text: string }
  say: string
}

const at = <T>(t: number, lines: [number, T][]) => lines.findLast(l => l[0] <= t)![1]
const clamp = (x: number) => Math.min(1, Math.max(0, x))
const ease = (x: number) => (x < 0.5 ? 2 * x * x : 1 - Math.pow(-2 * x + 2, 2) / 2)

export function frame(t: number): Frame {
  return {
    day: 1 + Math.round(30 * ease(clamp((t - 21.5) / 2.2))),
    alarm: t >= 4.5,
    test: at<Frame['test']>(t, [
      [0, { state: 'awake', text: 'awake, getting started' }],
      [4.5, { state: 'awake', text: 'awake, calling Start(30 * Day)' }],
      [10, { state: 'awake', text: 'awake, checking trial.Active()' }],
      [16.5, { state: 'sleep', text: 'asleep: time.Sleep(30 * Day)' }],
      [24, { state: 'awake', text: 'awake again' }],
    ]),
    say: at(t, [
      [0, 'The test starts. In here it’s midnight on 1 January 2000.'],
      [4.5, 'Start sets an alarm: end this trial on 31 January.'],
      [10, 'The test is still awake, doing things. So the clock doesn’t move. Not by a nanosecond.'],
      [16.5, 'Now the test goes to sleep. Look around: is anybody in here still awake?'],
      [21.5, 'No? Then it’s morning. The clock jumps to the next alarm.'],
      [25, '31 January. Nobody waited for the days in between, because nothing was going to happen in them.'],
    ]),
  }
}

export const end = 31
export const alt = 'An animation of a calendar for January 2000 inside a synctest bubble. While the test goroutine is awake, the date stays on 1 January. Once the test calls time.Sleep for thirty days and every goroutine is asleep, the date jumps straight to 31 January, where the next alarm is.'
