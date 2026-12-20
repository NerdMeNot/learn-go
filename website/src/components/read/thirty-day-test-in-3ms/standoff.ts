// The deadlock a bubble can't see: a goroutine asleep while holding a lock, and a test
// waiting for that lock, which doesn't count as asleep.
export type Frame = {
  wall: string
  inside: string
  lock: string
  reminder: { state: 'awake' | 'sleep'; text: string }
  test: { state: 'awake' | 'sleep' | 'bad'; text: string }
  verdict: string
  say: string
}

const at = <T>(t: number, lines: [number, T][]) => lines.findLast(l => l[0] <= t)![1]
const clamp = (x: number) => Math.min(1, Math.max(0, x))

export function frame(t: number): Frame {
  // Thirty real seconds, gently at first and then fast-forwarded.
  const p = clamp((t - 12) / 16.5)
  return {
    wall: `${Math.floor(30 * p * p)}s`,
    inside: '28 Jan 2000, 00:00:00',
    lock: t < 2.5 ? 'free' : 'held by the reminder',
    reminder: at<Frame['reminder']>(t, [
      [0, { state: 'awake', text: 'just woke up' }],
      [2.5, { state: 'awake', text: 'took the lock, sending the email' }],
      [6.5, { state: 'sleep', text: 'asleep for 1 minute, lock in hand' }],
    ]),
    test: at<Frame['test']>(t, [
      [0, { state: 'sleep', text: 'in synctest.Sleep' }],
      [12, { state: 'bad', text: 'waiting for the lock. not asleep, just waiting' }],
    ]),
    verdict: t >= 28.5 ? 'panic: test timed out after 30s' : '',
    say: at(t, [
      [0, '28 January. The reminder wakes up, takes the lock and tries to send the email.'],
      [6.5, 'The mail server says no. So it sleeps for a minute before trying again, and it doesn’t let go of the lock.'],
      [12, 'The test calls trial.Active(), which needs that lock. So the test waits.'],
      [17.5, 'The reminder will let go when the minute is up. The minute will pass when everybody is asleep.'],
      [23, 'And waiting for a mutex doesn’t count as asleep. So the minute never starts.'],
      [28.5, 'The bubble’s clock hasn’t moved at all. The one on the wall got to thirty seconds.'],
    ]),
  }
}

export const end = 34
export const alt = 'An animation. Inside a synctest bubble, a reminder goroutine takes a mutex and then sleeps for a minute while holding it. The test goroutine tries to take the same mutex and waits. Waiting for a mutex is not durable blocking, so the bubble clock never advances and the sleep never ends. The real clock runs to thirty seconds and go test kills the test.'
