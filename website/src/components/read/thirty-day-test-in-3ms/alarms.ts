// Two goroutines with alarms set for the same moment. Told twice: once on the real clock with
// nothing to order them, and once in a bubble where the test calls synctest.Wait first.
export type State = 'idle' | 'sleep' | 'awake' | 'bad' | 'good'
export type Frame = {
  clock: string
  left: number // 0 to 1: how far the clock has got towards the alarms
  expiry: { state: State; text: string }
  test: { state: State; text: string }
  over: boolean
  verdict: '' | 'PASS' | 'FAIL'
  say: string
}
export type Kind = 'race' | 'wait'

const at = <T>(t: number, lines: [number, T][]) => lines.findLast(l => l[0] <= t)![1]
const clamp = (x: number) => Math.min(1, Math.max(0, x))
type C = [State, string]
const c = ([state, text]: C) => ({ state, text })

function race(t: number): Frame {
  const left = clamp((t - 7) / 5)
  return {
    clock: `${Math.round(30 * left)}ms`,
    left,
    expiry: c(at<C>(t, [
      [0, ['sleep', 'alarm set for 30ms']],
      [12, ['awake', 'awake']],
      [18.5, ['idle', 'still getting up']],
      [22, ['awake', 'awake']],
      [25, ['good', 'got there first: over = true']],
    ])),
    test: c(at<C>(t, [
      [0, ['idle', 'about to sleep']],
      [3.5, ['sleep', 'alarm set for 30ms']],
      [12, ['awake', 'awake']],
      [16.5, ['bad', 'got there first: reads false']],
      [22, ['awake', 'awake']],
      [27, ['good', 'reads true']],
    ])),
    over: t >= 25,
    verdict: at(t, [[0, ''], [18.5, 'FAIL'], [22, ''], [27.5, 'PASS']]),
    say: at(t, [
      [0, 'Starting the trial sets an alarm: in 30ms, write over = true.'],
      [3.5, 'Then the test sets an alarm of its own: wake me up in 30ms.'],
      [12, 'Both alarms go off. Two goroutines wake up, and nothing says who goes first.'],
      [16.5, 'If it’s the test, it looks before anybody has written anything. The test fails.'],
      [22, 'Same code. Run it again.'],
      [25, 'This time the expiry gets there first, so the test reads true and passes.'],
    ]),
  }
}

function wait(t: number): Frame {
  return {
    clock: '31 Jan 2000',
    left: 1,
    expiry: c(at<C>(t, [
      [0, ['awake', 'awake']],
      [10, ['awake', 'my go then']],
      [12, ['good', 'over = true. done']],
    ])),
    test: c(at<C>(t, [
      [0, ['awake', 'awake']],
      [4, ['sleep', 'in synctest.Wait()']],
      [16, ['awake', 'Wait has returned']],
      [19, ['good', 'reads true']],
    ])),
    over: t >= 12,
    verdict: t >= 20 ? 'PASS' : '',
    say: at(t, [
      [0, 'In the bubble, at the same moment. Both alarms have just gone off.'],
      [4, 'But now the first thing the test says is: I’ll stay here until everybody else is asleep or finished.'],
      [10, 'So there’s only one goroutine that can go. The expiry writes true and finishes.'],
      [16, 'Now nobody else is awake, so Wait returns.'],
      [19.5, 'The test reads true. It can’t happen in any other order.'],
    ]),
  }
}

export const scenes: Record<Kind, { end: number; frame: (t: number) => Frame; alt: string }> = {
  race: { end: 32, frame: race, alt: 'An animation. A trial sets a 30 millisecond alarm to mark itself over, and a test sets a 30 millisecond alarm to check it. Both goroutines wake up together. In the first run the test looks first, reads false and fails. In the second run the expiry goes first, the test reads true and passes.' },
  wait: { end: 25, frame: wait, alt: 'An animation. The same two goroutines wake at the same fake moment, but the test calls synctest.Wait first. The expiry is the only one that can run, so it marks the trial over. Then Wait returns, the test reads true, and passes.' },
}
