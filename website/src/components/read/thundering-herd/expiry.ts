// Queries per minute from 9:55 to 10:06, from the "expiry" and "jitter" runs: the same 500
// products and the same morning, first with one expiry time for all and then with jitter.
export const END = 36
export const MINUTES = ['9:55', '9:56', '9:57', '9:58', '9:59', '10:00', '10:01', '10:02', '10:03', '10:04', '10:05', '10:06']
const same = { queries: [0, 0, 0, 0, 0, 500, 400, 300, 200, 100, 0, 0], refused: [0, 0, 0, 0, 0, 400, 300, 200, 100, 0, 0, 0] }
const spread = { queries: [45, 37, 42, 47, 37, 42, 48, 38, 38, 37, 48, 41], refused: Array<number>(12).fill(0) }
// The second at which each minute's bar starts to grow.
const sameAt = [2.2, 2.7, 3.2, 3.7, 4.2, 5.6, 10, 11.6, 13.2, 14.8, 16.2, 16.8]
const spreadAt = MINUTES.map((_, i) => 22 + i * 0.75)
const SECOND = 19.5

const clamp = (x: number) => Math.min(1, Math.max(0, x))
const ease = (x: number) => (x < 0.5 ? 2 * x * x : 1 - Math.pow(-2 * x + 2, 2) / 2)

export function frame(t: number) {
  const [data, starts] = t < SECOND ? [same, sameAt] : [spread, spreadAt]
  let errors = 0
  const bars = MINUTES.map((_, i) => {
    const p = ease(clamp((t - starts[i]) / 0.7))
    if (p === 1) errors += data.refused[i]
    return { ok: (data.queries[i] - data.refused[i]) * p, refused: data.refused[i] * p, value: p === 1 && data.queries[i] ? String(data.queries[i]) : '' }
  })
  const say = ([
    [0, "Five hundred products, all cached at nine o'clock. So all five hundred expire at ten."],
    [5.6, 'Ten o\'clock. Five hundred queries, one per product, just as singleflight promised. Four hundred are refused.'],
    [10, 'Those four hundred are still not cached a minute later. So they all try again.'],
    [13.2, 'And again. It takes five minutes to get through, and a thousand requests fail.'],
    [SECOND, 'Same morning, one change: every key gets its own expiry time, up to six minutes either side.'],
    [25.5, 'Now about forty come due each minute. Nobody gets near the line.'],
    [31.6, 'Same products, same database, same hour. Not one error page.'],
  ] as [number, string][]).findLast(l => l[0] <= t)![1]
  return { bars, errors: errors.toLocaleString('en-US'), label: t < SECOND ? 'every key expires at 10:00' : 'every key has its own expiry', say }
}
