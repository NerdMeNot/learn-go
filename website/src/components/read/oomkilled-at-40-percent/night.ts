// The same minute twice: first as the dashboard saw it, then as it happened.
// Every reading comes from the two recorded runs of night/, parsed out of their output.
import data from '../../../data/guides/articles-oomkilled-at-40-percent.json'

type Point = [number, number] // seconds into the minute, % of the limit
const out = (session: 'night' | 'closeup') => (data.sessions as any)[session][1].out as string

export const looks: Point[] = [...out('night').matchAll(/^\s+(\d+):(\d\d)\s+[█░]+\s+(\d+)%/gm)]
  .map(m => [+m[1] * 60 + +m[2], +m[3]])
const close: Point[] = [...out('closeup').matchAll(/^\s+([\d.]+)s\s+[█░]+\s+(\d+)%/gm)]
  .map(m => [+m[1], +m[2]])
// While the container is full nobody in it can take a reading. That stretch is drawn flat.
for (let i = close.length - 1; i > 0; i--) {
  if (close[i][0] - close[i - 1][0] > 1) close.splice(i, 0, [close[i][0] - 0.05, close[i - 1][1]])
}
const last = close[close.length - 1]
// Outside the close-up nobody sampled finely, so the line is drawn flat there.
export const real: Point[] = [[0, close[0][1]], ...close, [60, last[1]]]

export const END = 31
const FIRST = [1.2, 9.2] as const // when the dashboard's pass starts and ends
const SECOND = 14

const fullAt = close.find(p => p[1] === 100)![0]
const droppedAt = close.find(p => p[0] > fullAt && p[1] < 60)![0]

// [clock second, second of the minute]: the second pass slows right down for the interesting part
const pace: [number, number][] = [
  [SECOND, 0], [SECOND + 2, 30], [SECOND + 6.5, fullAt], [SECOND + 10, droppedAt], [SECOND + 12, 60],
]

function minuteAt(t: number) {
  if (t <= pace[0][0]) return 0
  for (let i = 1; i < pace.length; i++) {
    const [a, b] = [pace[i - 1], pace[i]]
    if (t < b[0]) return a[1] + ((b[1] - a[1]) * (t - a[0])) / (b[0] - a[0])
  }
  return 60
}

export function frame(t: number) {
  const first = Math.max(0, Math.min(60, ((t - FIRST[0]) / (FIRST[1] - FIRST[0])) * 60))
  const second = t < SECOND ? -1 : minuteAt(t)
  let say = 'One minute in the life of our service. The dashboard looks every 15 seconds.'
  if (t >= 4.5) say = 'It looks up, writes down a number, and looks away again.'
  if (t >= FIRST[1]) say = "This is the graph you'd get. About 40%, all the way. A lovely quiet minute."
  if (t >= SECOND) say = "Now the same minute again, and this time we don't look away."
  if (second >= 31) say = 'Just after the reading at 30, someone uploads a file.'
  if (second >= fullAt) say = 'Full. It sits against the limit for six seconds, and then Linux kills it.'
  if (second >= droppedAt) say = "It's restarted, and back at 40% with seconds to spare before the next look."
  if (second >= 60) say = 'The whole crash fitted between the reading at 30 and the reading at 45.'
  return {
    say,
    second,
    head: t < FIRST[1] ? first : second < 0 || second >= 60 ? -1 : second,
    shown: looks.map(p => t >= FIRST[0] && p[0] <= first),
    dashTo: t < FIRST[0] ? -1 : first,
  }
}

// The drawing's coordinates: 600 wide for the minute, 100 high for 0% to 100%.
export const x = (s: number) => s * 10
export const y = (pct: number) => 100 - pct
function upTo(points: Point[], until: number) {
  if (until < 0) return ''
  const pts: Point[] = []
  for (let i = 0; i < points.length; i++) {
    const p = points[i]
    if (p[0] <= until) { pts.push(p); continue }
    const q = points[i - 1]
    if (q) pts.push([until, q[1] + ((p[1] - q[1]) * (until - q[0])) / (p[0] - q[0])])
    break
  }
  return pts.map((p, i) => `${i ? 'L' : 'M'}${x(p[0]).toFixed(1)} ${y(p[1]).toFixed(1)}`).join('')
}
export const dashPath = (until: number) => upTo(looks, until)
export const realPath = (until: number) => upTo(real, until)
