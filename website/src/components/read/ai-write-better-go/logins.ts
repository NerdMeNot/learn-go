// One unlucky order for two calls to Login("ada") to run in. A frame is a pure function of seconds.
type Side = { text: string; on: boolean }
type Frame = { say: string; count: number; tone: 'plain' | 'bad'; laptop: Side; phone: Side }

export const end = 33
export const alt = 'Ada logs in on a laptop and a phone at the same moment. The laptop’s goroutine reads the count, 0. Before it writes anything back, the phone’s goroutine reads the count too, also 0. The laptop adds one and stores 1. The phone adds one to the 0 it read and also stores 1. Ada logged in twice and the count says 1.'

const wait = { text: 'about to call Login("ada")', on: false }
const steps: (Frame & { at: number })[] = [
  { at: 0, count: 0, tone: 'plain', laptop: wait, phone: wait, say: 'Ada logs in on a laptop and a phone, at the same moment. Two goroutines, one map.' },
  { at: 6, count: 0, tone: 'plain', laptop: { text: 'line 26: read the count. It’s 0.', on: true }, phone: wait, say: 'The laptop’s goroutine reads the count.' },
  { at: 11, count: 0, tone: 'plain', laptop: { text: 'holding a copy that says 0', on: false }, phone: { text: 'line 26: read the count. It’s 0.', on: true }, say: 'Before it can write anything back, the phone’s goroutine reads the count too.' },
  { at: 17, count: 1, tone: 'plain', laptop: { text: 'line 29: 0 + 1, store 1', on: true }, phone: { text: 'holding a copy that says 0', on: false }, say: 'The laptop adds one and stores the answer.' },
  { at: 22, count: 1, tone: 'plain', laptop: { text: 'done', on: false }, phone: { text: 'line 29: 0 + 1, store 1', on: true }, say: 'The phone adds one to the 0 it read a moment ago, and stores that.' },
  { at: 27, count: 1, tone: 'bad', laptop: { text: 'done', on: false }, phone: { text: 'done', on: false }, say: 'Ada logged in twice. The map says once. No error, no panic, just the wrong number.' },
]

export function frame(t: number): Frame {
  return steps.findLast(s => s.at <= t) ?? steps[0]
}
