// Three workers asking one outbox for work, with three different SELECTs.
// A pure function from seconds to the screen.
type State = 'idle' | 'busy' | 'bad' | 'wait'
type Cell = { state: State; text: string }
export type Frame = { act: string; workers: Cell[]; rows: Cell[]; say: string }

const at = <T>(t: number, steps: [number, T][]) => steps.findLast(s => s[0] <= t)![1]
const c = (state: State, text: string): Cell => ({ state, text })

const ask = c('idle', 'any work?')
const free = c('idle', 'not sent')
const all = (x: Cell) => [x, x, x]

export function frame(t: number): Frame {
  return {
    act: t < 11 ? 'SELECT … LIMIT 1' : t < 22.5 ? 'SELECT … LIMIT 1 FOR UPDATE' : 'SELECT … LIMIT 1 FOR UPDATE SKIP LOCKED',
    workers: at(t, [
      [0, all(ask)],
      [3.5, all(c('bad', 'emailing person 1'))],
      [11, all(ask)],
      [14.5, [c('busy', 'emailing person 1'), c('wait', 'waiting for row 1'), c('wait', 'waiting for row 1')]],
      [22.5, all(ask)],
      [25.5, [c('busy', 'emailing person 1'), c('idle', 'row 1’s taken. next?'), ask]],
      [27, [c('busy', 'emailing person 1'), c('busy', 'emailing person 2'), c('idle', '1’s taken. 2’s taken. next?')]],
      [28.5, [c('busy', 'emailing person 1'), c('busy', 'emailing person 2'), c('busy', 'emailing person 3')]],
    ]),
    rows: at(t, [
      [0, all(free)],
      [3.5, [c('bad', 'A, B and C all have it'), free, free]],
      [11, all(free)],
      [14.5, [c('busy', 'locked by A'), free, free]],
      [22.5, all(free)],
      [25.5, [c('busy', 'locked by A'), free, free]],
      [27, [c('busy', 'locked by A'), c('busy', 'locked by B'), free]],
      [28.5, [c('busy', 'locked by A'), c('busy', 'locked by B'), c('busy', 'locked by C')]],
    ]),
    say: at(t, [
      [0, 'Three workers, three people waiting for an email. Each worker asks for the first unsent row.'],
      [3.5, 'Looking at a row doesn’t do anything to it, so all three get the same one.'],
      [7.5, 'Person 1 gets three welcome emails. They have never felt so welcome.'],
      [11, 'Add FOR UPDATE. Now whoever reads a row also locks it.'],
      [14.5, 'A gets row 1. B and C also want row 1, so they stand there until A has finished.'],
      [18.5, 'Nobody is emailed twice. But only one worker is ever working.'],
      [22.5, 'Add two more words: SKIP LOCKED.'],
      [25.5, 'A gets row 1. B finds it locked and, instead of waiting, moves on.'],
      [27, 'B takes row 2. C walks past both.'],
      [28.5, 'Three workers, three rows, all at once, one email each.'],
    ]),
  }
}

export const end = 34
export const alt = 'An animation of three workers and three unsent rows, three times over. With a plain SELECT, all three workers take row 1 and person 1 is emailed three times. With FOR UPDATE, worker A locks row 1 and workers B and C wait behind it. With FOR UPDATE SKIP LOCKED, A takes row 1, B skips it and takes row 2, C skips both and takes row 3, and all three work at once.'
