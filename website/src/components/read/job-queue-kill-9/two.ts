// Two workers claiming at the same instant, twice: first with a SELECT and then an UPDATE,
// then with one statement that does both. A pure function from seconds to the screen.
export type State = 'idle' | 'busy' | 'bad' | 'wait'
export type Frame = {
  act: string
  workers: { state: State; code: string; text: string }[]
  jobs: { owner: string; state: State }[]
  mails: [number, number]
  say: string
}

const at = <T>(t: number, lines: [number, T][]) => lines.findLast(l => l[0] <= t)![1]
type W = [State, string, string]
const w = ([state, code, text]: W) => ({ state, code, text })

export function frame(t: number): Frame {
  const a = at<W>(t, [
    [0, ['idle', '…', 'ready for work']],
    [4, ['busy', 'SELECT', '“job 1 is free”']],
    [10.5, ['busy', 'UPDATE job 1', '“mine”']],
    [15.5, ['bad', 'send', 'emailing user 1']],
    [20, ['idle', '…', 'ready for work']],
    [23.5, ['busy', 'UPDATE … RETURNING', 'finding a job and taking it']],
    [27, ['busy', 'got job 1', '“mine”']],
    [31, ['busy', 'send', 'emailing user 1']],
  ])
  const b = at<W>(t, [
    [0, ['idle', '…', 'ready for work']],
    [7, ['busy', 'SELECT', '“job 1 is free”']],
    [12.5, ['busy', 'UPDATE job 1', '“mine”']],
    [15.5, ['bad', 'send', 'emailing user 1']],
    [20, ['idle', '…', 'ready for work']],
    [23.5, ['wait', 'UPDATE … RETURNING', 'waiting for A’s statement to finish']],
    [27, ['busy', 'got job 2', '“mine”']],
    [31, ['busy', 'send', 'emailing user 2']],
  ])
  const j1 = at<[string, State]>(t, [
    [0, ['free', 'idle']], [10.5, ['worker A', 'busy']], [12.5, ['worker B', 'bad']],
    [20, ['free', 'idle']], [23.5, ['worker A', 'busy']],
  ])
  const j2 = at<[string, State]>(t, [[0, ['free', 'idle']], [27, ['worker B', 'busy']]])
  return {
    act: t < 20 ? 'look, then write' : 'look and write in one go',
    workers: [w(a), w(b)],
    jobs: [j1, j2].map(([owner, state]) => ({ owner, state })),
    mails: at<[number, number]>(t, [[0, [0, 0]], [15.5, [2, 0]], [20, [0, 0]], [31, [1, 1]]]),
    say: at(t, [
      [0, 'Two workers, two jobs waiting. Claiming a job takes two steps: look for a free one, then write your name on it.'],
      [4, 'A looks. Job 1 is free.'],
      [7, 'Before A has written anything down, B looks. Job 1 is free.'],
      [10.5, 'A writes its name on job 1.'],
      [12.5, 'And then B writes its name on job 1. Nobody gets an error.'],
      [15.5, 'So they both send it. User 1 is welcomed twice, and job 2 hasn’t been touched.'],
      [20, 'Same two workers, same instant. This time looking and writing are one statement.'],
      [23.5, 'A’s statement goes first. B’s has to wait until it’s completely finished.'],
      [27, 'Now B looks. Job 1 isn’t free any more, so B gets job 2.'],
      [31, 'Two workers, two jobs, one email each.'],
    ]),
  }
}

export const end = 36
export const alt = 'An animation, in two halves. First, worker A selects job 1, and before it updates the row worker B selects job 1 too. Both write their name on it, both send it, and user 1 gets two emails. Then the same moment with a single UPDATE that finds and takes a job: A takes job 1, B waits for it to finish and takes job 2, and each user gets one email.'
