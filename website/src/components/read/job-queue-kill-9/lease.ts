// A job on a lease: worker A takes it, sends, dies; the clock runs out; worker B sends it again.
export type State = 'idle' | 'busy' | 'bad' | 'wait' | 'gone'
export type Frame = {
  workers: { state: State; text: string }[]
  row: string
  left: number // 0 to 1: how much of the lease is left
  clock: string
  mails: number
  say: string
}

const at = <T>(t: number, lines: [number, T][]) => lines.findLast(l => l[0] <= t)![1]
type W = [State, string]
const w = ([state, text]: W) => ({ state, text })
const clamp = (x: number) => Math.min(1, Math.max(0, x))

export function frame(t: number): Frame {
  // The three seconds of the lease are stretched over sixteen seconds of animation.
  const second = t >= 21
  const left = t < 1.5 ? 0 : second ? 1 - clamp((t - 21) / 16) * 0.3 : 1 - clamp((t - 1.5) / 16)
  const a = at<W>(t, [
    [0, ['idle', 'ready for work']],
    [1.5, ['busy', 'got Ada’s job']],
    [5, ['busy', 'sent. waiting to hear back']],
    [9.5, ['bad', 'kill -9']],
  ])
  const b = at<W>(t, [
    [0, ['gone', 'not started yet']],
    [12, ['wait', 'anything for me? not yet']],
    [17.5, ['wait', 'anything for me?']],
    [21, ['busy', 'got Ada’s job, attempt 2']],
    [25.5, ['bad', 'sent']],
  ])
  return {
    workers: [w(a), w(b)],
    row: t < 1.5 ? 'queued' : t < 21 ? 'running · worker A · attempt 1' : 'running · worker B · attempt 2',
    left,
    clock: t < 1.5 ? 'no lease yet' : !second && left === 0 ? 'time’s up' : second ? 'B’s lease' : 'A’s lease',
    mails: t < 5 ? 0 : t < 25.5 ? 1 : 2,
    say: at(t, [
      [0, 'Ada’s job is waiting for somebody to take it.'],
      [1.5, 'Worker A takes it. The row now says: A’s, for the next three seconds.'],
      [5, 'A sends the email. It lands. A is waiting for the provider to say so.'],
      [9.5, 'And A is killed. It’s not coming back for this job.'],
      [12, 'Worker B asks for work. The lease hasn’t run out, so as far as anyone knows A is still busy. B waits.'],
      [17.5, 'Time’s up. A didn’t finish, so the job is anybody’s again.'],
      [21, 'B takes it as attempt 2, and does the only thing it knows how to do with this job.'],
      [25.5, 'It sends Ada a welcome email. Her second one.'],
    ]),
  }
}

export const end = 31
export const alt = 'An animation. Worker A takes a job with a three second lease, sends the email, and is killed while waiting for the provider to answer. Worker B waits until the lease runs out, takes the job as attempt 2, and sends the email again. Ada ends up with two emails.'
