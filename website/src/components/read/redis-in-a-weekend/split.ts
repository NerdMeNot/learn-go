// The same command arriving twice: once at a server that believes one Read is one message, and
// once at a server that reads the length first. A pure function of seconds. The byte counts are
// from the run in the article: 31 bytes of header, 8,893 of numbers, 2 for the final \r\n, and
// Reads of 4,096, 4,096 and 734.
export type Cell = 'empty' | 'here' | 'kept' | 'wrong'
export type Frame = {
  cells: Cell[]
  scoop: [number, number] | null // the cells this Read is taking
  read: string
  stored: string
  fill: number // 0..1 of the value we have
  bad: boolean
  cli: string
  answered: boolean
  say: string
}
export type Mode = 'naive' | 'framed'

export const CELLS = 45
const R1: [number, number] = [0, 21], R2: [number, number] = [21, 42], R3: [number, number] = [42, 45]
const clamp = (x: number) => Math.min(1, Math.max(0, x))
const at = <T>(t: number, xs: [number, T][]) => xs.findLast(x => x[0] <= t)![1]

type Beat = {
  scoop: [number, number] | null
  kept: number
  wrong: [number, number] | null
  read: string
  stored: string
  fill: number
  bad: boolean
  answered: boolean
  say: string
}
const base: Beat = { scoop: null, kept: 0, wrong: null, read: 'nothing yet', stored: 'nothing yet', fill: 0, bad: false, answered: false, say: '' }

const naive: [number, Beat][] = [
  [0, { ...base, say: 'redis-cli pours in one command: “set count”, and then 8,893 bytes of numbers.' }],
  [5.5, { ...base, scoop: R1, read: '4,096 bytes', say: 'We call Read. Our bucket holds 4,096 bytes, so that’s what we get.' }],
  [10.5, { ...base, kept: 21, read: '4,096 bytes', stored: '4,065 of 8,893 bytes', fill: 4065 / 8893, bad: true, say: 'We assume that’s the whole message. It has a key and a value in it, so we store the value.' }],
  [15.5, { ...base, kept: 21, read: '4,096 bytes', stored: '4,065 of 8,893 bytes', fill: 4065 / 8893, bad: true, answered: true, say: 'We say OK. redis-cli is delighted, and goes home.' }],
  [20, { ...base, kept: 21, wrong: R2, scoop: R2, read: '4,096 bytes', stored: '4,065 of 8,893 bytes', fill: 4065 / 8893, bad: true, answered: true, say: 'We call Read again, get the middle of the numbers, and try to obey them as a new command.' }],
  [25, { ...base, kept: 21, wrong: [21, 45], scoop: R3, read: '734 bytes', stored: '4,065 of 8,893 bytes', fill: 4065 / 8893, bad: true, answered: true, say: 'And again with the last 734. We kept less than half of it, and we said OK.' }],
]

const framed: [number, Beat][] = [
  [0, { ...base, say: 'Same command, same 8,893 bytes of numbers.' }],
  [5.5, { ...base, scoop: [0, 1], read: 'the header', stored: '0 of 8,893 bytes', say: 'This time we read the header first. It says the value is 8,893 bytes long, so we know what we’re waiting for.' }],
  [11, { ...base, kept: 21, scoop: R1, read: '4,096 bytes', stored: '4,065 of 8,893 bytes', fill: 4065 / 8893, say: 'First bucketful. We have 4,065 of the 8,893. That isn’t all of it, so we don’t answer.' }],
  [16, { ...base, kept: 42, scoop: R2, read: '4,096 bytes', stored: '8,161 of 8,893 bytes', fill: 8161 / 8893, say: 'Second bucketful. 8,161. Still not all of it, so we still don’t answer.' }],
  [21, { ...base, kept: 45, scoop: R3, read: '734 bytes', stored: '8,893 of 8,893 bytes', fill: 1, say: 'Third bucketful. Now that’s all of it.' }],
  [24.5, { ...base, kept: 45, read: '734 bytes', stored: '8,893 of 8,893 bytes', fill: 1, answered: true, say: 'So now we store it, and now we say OK.' }],
]

function frameOf(beats: [number, Beat][]) {
  return (t: number): Frame => {
    const b = at(t, beats)
    const arrived = Math.round(CELLS * clamp((t - 0.8) / 3.4))
    return {
      cells: Array.from({ length: CELLS }, (_, i) =>
        i < b.kept ? 'kept' : b.wrong && i >= b.wrong[0] && i < b.wrong[1] ? 'wrong' : i < arrived ? 'here' : 'empty'),
      scoop: b.scoop, read: b.read, stored: b.stored, fill: b.fill, bad: b.bad,
      cli: b.answered ? 'OK' : t < 0.8 ? '…' : 'waiting for an answer',
      answered: b.answered, say: b.say,
    }
  }
}

export const modes: Record<Mode, { end: number; frame: (t: number) => Frame; alt: string }> = {
  naive: { end: 31, frame: frameOf(naive), alt: 'An animation. redis-cli sends one command with 8,893 bytes of numbers in it. The server’s first Read returns 4,096 bytes, so it stores the first 4,065 bytes of the value and answers OK. The rest arrives in two more Reads, which the server mistakes for new commands.' },
  framed: { end: 29, frame: frameOf(framed), alt: 'An animation. The same command arrives. This time the server reads the header first, which says the value is 8,893 bytes long. It keeps reading through three Reads until it has all 8,893 bytes, and only then stores the value and answers OK.' },
}
