// A signup that dies between its two writes, twice: without a transaction, then with one.
// A pure function from seconds to the screen.
type Line = 'idle' | 'ran' | 'dead'
type Row = 'none' | 'pencil' | 'ink' | 'missing'
export type Frame = {
  act: string
  lines: { code: string; state: Line }[]
  users: Row
  outbox: Row
  say: string
}

const at = <T>(t: number, steps: [number, T][]) => steps.findLast(s => s[0] <= t)![1]
const words: Record<Row, string> = { none: 'nothing yet', pencil: 'you@ (not committed)', ink: 'you@example.com', missing: 'nothing, ever' }
export const label = (r: Row) => words[r]

const plain = ['INSERT INTO users', 'INSERT INTO outbox']
const tx = ['BEGIN', 'INSERT INTO users', 'INSERT INTO outbox', 'COMMIT']
const lines = (codes: string[], states: Line[]) => codes.map((code, i) => ({ code, state: states[i] }))
const I: Line = 'idle', R: Line = 'ran', D: Line = 'dead'

export function frame(t: number): Frame {
  return {
    act: t < 14 ? 'two separate writes' : 'the same two writes, in one transaction',
    lines: at(t, [
      [0, lines(plain, [I, I])],
      [3.5, lines(plain, [R, I])],
      [7, lines(plain, [R, D])],
      [14, lines(tx, [R, I, I, I])],
      [17, lines(tx, [R, R, I, I])],
      [20.5, lines(tx, [R, R, D, I])],
      [25, lines(tx, [R, R, R, I])],
      [29, lines(tx, [R, R, R, R])],
    ]),
    users: at<Row>(t, [[0, 'none'], [3.5, 'ink'], [14, 'none'], [17, 'pencil'], [20.5, 'none'], [25, 'pencil'], [29, 'ink']]),
    outbox: at<Row>(t, [[0, 'none'], [10, 'missing'], [14, 'none'], [25, 'pencil'], [29, 'ink']]),
    say: at(t, [
      [0, 'A signup has two things to write down: the account, and that we owe them an email.'],
      [3.5, 'The account goes in first. It’s saved the instant that line has run.'],
      [7, 'And then the program dies, before the second line.'],
      [10, 'They have an account. There’s no row saying they get an email, and nothing will ever go looking.'],
      [14, 'Same two writes, with BEGIN in front.'],
      [17, 'The account is written, but in pencil. Nobody outside this transaction can see it.'],
      [20.5, 'Same death, same place. Postgres rubs the pencil out.'],
      [25, 'They try again. Both rows, both still in pencil.'],
      [29, 'COMMIT inks them in together. There was never a moment with only one.'],
    ]),
  }
}

export const end = 34.5
export const alt = 'An animation in two halves. First, a signup inserts a row into users and the program dies before it can insert into outbox: the user exists and the outbox stays empty. Then the same thing inside a transaction: the user row is uncommitted when the program dies, so Postgres discards it. On the retry both rows are written and COMMIT makes them appear at the same instant.'
