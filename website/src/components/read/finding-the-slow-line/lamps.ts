// What Lamps.astro shows at a given second: "cheapest lamps" answered twice, by sorting the
// catalogue and then filtering it, and by filtering it first. One square is ten products, so
// 500 squares are the 5,000 products and 26 of them are the 260 lamps. Prices and speeds are drawn.
export const END = 29
export const N = 500
const LAMPS = 26

export type Item = { lamp: boolean; price: number; rank: number; lampRank: number }
export const items: Item[] = (() => {
  let s = 11
  const rand = () => (s = (s * 48271) % 2147483647) / 2147483647
  const out: Item[] = Array.from({ length: N }, () => ({ lamp: false, price: rand(), rank: 0, lampRank: -1 }))
  for (let n = 0; n < LAMPS; ) {
    const i = Math.floor(rand() * N)
    if (!out[i].lamp) { out[i].lamp = true; n++ }
  }
  const byPrice = [...out].sort((a, b) => a.price - b.price)
  byPrice.forEach((it, r) => { it.rank = r })
  byPrice.filter(it => it.lamp).forEach((it, r) => { it.lampRank = r })
  return out
})()

// Where each item sits after `level` rounds of splitting into cheaper and dearer halves.
function arranged(list: Item[], rank: (it: Item) => number, levels: number) {
  const n = list.length
  return Array.from({ length: levels + 1 }, (_, k) =>
    [...list].sort((a, b) => Math.floor((rank(a) * 2 ** k) / n) - Math.floor((rank(b) * 2 ** k) / n)))
}
const all = arranged(items, it => it.rank, 9)
const lampsOnly = arranged(items.filter(it => it.lamp), it => it.lampRank, 5)
const sortedLamps = all[9].filter(it => it.lamp)

const step = (t: number, from: number, to: number, levels: number) =>
  Math.min(levels, Math.max(0, Math.floor(((t - from) / (to - from)) * (levels + 1))))

type Side = { cells: (Item | null)[]; dim: boolean; status: string; done: boolean }
function pad(list: Item[]): (Item | null)[] {
  return [...list, ...Array<null>(N - list.length).fill(null)]
}

function asWritten(t: number): Side {
  if (t < 4) return { cells: all[0], dim: false, status: 'waiting to start', done: false }
  if (t < 19) return { cells: all[step(t, 4, 19, 9)], dim: false, status: 'sorting 5,000 products', done: false }
  if (t < 22.5) return { cells: all[9], dim: t >= 19.8, status: 'now throwing out what isn’t a lamp', done: false }
  return { cells: pad(sortedLamps), dim: false, status: '260 lamps, cheapest first', done: true }
}

function filterFirst(t: number): Side {
  if (t < 4) return { cells: all[0], dim: false, status: 'waiting to start', done: false }
  if (t < 7.5) return { cells: all[0], dim: t >= 4.8, status: 'throwing out what isn’t a lamp', done: false }
  if (t < 12) return { cells: pad(lampsOnly[step(t, 8.3, 12, 5)]), dim: false, status: 'sorting 260 lamps', done: false }
  return { cells: pad(lampsOnly[5]), dim: false, status: '260 lamps, cheapest first', done: true }
}

export function frame(t: number) {
  const say = ([
    [0, 'Somebody wants the cheapest lamps. 5,000 products, and the teal ones are the 260 lamps. A stronger colour is a higher price.'],
    [4, 'On the left, our code: sort everything first. On the right: throw out the non-lamps first.'],
    [8.3, 'The right has 260 things left to sort. The left is carefully putting garden trowels in price order.'],
    [12, 'The right is finished. The left is still going. So many trowels.'],
    [19, 'The left is sorted at last, and can now find out that it only wanted the lamps.'],
    [22.5, 'Same lamps, same order. One of them put the entire shop in price order first.'],
  ] as [number, string][]).findLast(l => l[0] <= t)![1]
  return { sides: [asWritten(t), filterFirst(t)], say }
}
