// Two INCRs on the same counter, where the read and the write each take the lock separately.
export type Client = { steps: [string, string, string]; state: 'idle' | 'busy' | 'wrong' }
export type Frame = { value: string; wrong: boolean; a: Client; b: Client; say: string }

const c = (read = '', add = '', write = '', state: Client['state'] = 'busy'): Client => ({ steps: [read, add, write], state })
const idle = c('', '', '', 'idle')
const beats: [number, Frame][] = [
  [0, { value: '41', wrong: false, a: idle, b: idle, say: 'Two people load our homepage at the same moment. The counter says 41.' }],
  [4, { value: '41', wrong: false, a: c('41'), b: idle, say: 'A takes the pen, reads 41, and puts the pen down.' }],
  [8.5, { value: '41', wrong: false, a: c('41'), b: c('41'), say: 'B wants the pen. It’s free! B reads 41, and puts it down.' }],
  [13.5, { value: '42', wrong: false, a: c('41', '42', '42'), b: c('41'), say: 'A adds one, picks the pen back up, and writes 42.' }],
  [18.5, { value: '42', wrong: true, a: c('41', '42', '42'), b: c('41', '42', '42', 'wrong'), say: 'B adds one to the number it read, which was 41. So B writes 42 as well.' }],
  [23.5, { value: '42', wrong: true, a: c('41', '42', '42'), b: c('41', '42', '42', 'wrong'), say: 'Two visits, and the counter went up by one. Nobody touched the map without the pen.' }],
]

export const end = 30
export const frame = (t: number) => beats.findLast(b => b[0] <= t)![1]
