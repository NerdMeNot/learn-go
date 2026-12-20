// What Photos.astro shows at a given second. The totals are from the article's first CPU profile:
// 3,580ms at one sample every 10ms is 358 photos, sort.partition_func was running in 42 of them
// (420ms flat) and on the stack in 177 (1,770ms cum). The order of the squares, and the three
// photos shown up close, are drawn.
export const END = 31
export const TOTAL = 358
const RUNNING = 42
const WAITING = 135

export type Mark = 'run' | 'wait' | 'none'

// A fixed shuffle, with the three close-up photos first.
export const marks: Mark[] = (() => {
  const rest: Mark[] = [
    ...Array<Mark>(RUNNING - 1).fill('run'),
    ...Array<Mark>(WAITING - 1).fill('wait'),
    ...Array<Mark>(TOTAL - RUNNING - WAITING - 1).fill('none'),
  ]
  let s = 7
  for (let i = rest.length - 1; i > 0; i--) {
    s = (s * 48271) % 2147483647
    const j = s % (i + 1)
    ;[rest[i], rest[j]] = [rest[j], rest[i]]
  }
  return ['run', 'wait', 'none', ...rest]
})()

type Call = { name: string; role: 'plain' | 'run' | 'wait' | 'other' }
const stacks: Call[][] = [
  [{ name: 'Search', role: 'plain' }, { name: 'sort.partition_func', role: 'run' }],
  [
    { name: 'Search', role: 'plain' },
    { name: 'sort.partition_func', role: 'wait' },
    { name: 'Search.func1', role: 'plain' },
    { name: 'url.Values.Get', role: 'other' },
  ],
  [{ name: 'Search', role: 'plain' }, { name: 'json.Encode', role: 'other' }],
]
const flashes = [3.4, 9.4, 15]

export function frame(t: number) {
  const scene = t < 7.6 ? 0 : t < 13.6 ? 1 : 2
  const fill = t < 19 ? 0 : Math.min(1, (t - 19) / 5)
  const taken = fill > 0 ? Math.round(3 + (TOTAL - 3) * fill * fill * (3 - 2 * fill)) : flashes.filter(f => t >= f).length
  const flash = flashes.some(f => t >= f && t < f + 0.7)
  const say = ([
    [0, 'Our server is busy answering searches. A hundred times a second, Go takes a photo of it.'],
    [3.4, 'Photo one. sort is running its own code. That counts towards flat, and towards cum.'],
    [9.4, 'Photo two. sort called something, and is waiting for it. No flat this time. Still cum.'],
    [15, "Photo three. There's no sort in it at all. sort gets nothing."],
    [19, 'Now let it keep taking photos for the whole three seconds.'],
    [24.2, '358 photos. sort was the one running in 42 of them. That is its flat: 11.7%.'],
    [27.4, 'And it was somewhere in the photo in 177 of them. That is its cum: 49.4%.'],
  ] as [number, string][]).findLast(l => l[0] <= t)![1]
  return {
    stack: stacks[scene],
    live: t < 19,
    flash,
    taken,
    showFlat: t >= 24.2,
    showCum: t >= 27.4,
    say,
  }
}
