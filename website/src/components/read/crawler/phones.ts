// What PhoneLines shows at a given second. The goroutine and memory marks (104 / 12 MB,
// 1,000 / 21 MB, 5,000 / 70 MB) are the readings from the recorded run of naive/.
export const END = 28
export const SQUARES = 400

// [second, goroutines, share of lines on a call, share of lines hung up but reserved]
const marks: [number, number, number, number][] = [
  [0, 1, 0.01, 0], [3, 1, 0.01, 0], [3.6, 4, 0.01, 0], [6, 4, 0.02, 0.01], [6.6, 16, 0.02, 0.01],
  [9, 16, 0.03, 0.02], [11, 104, 0.07, 0.05], [12.5, 104, 0.08, 0.07], [15, 1000, 0.2, 0.22],
  [17.5, 1000, 0.22, 0.28], [20, 5000, 0.4, 0.6], [END, 5000, 0.4, 0.6],
]
const num = (n: number) => Math.round(n).toLocaleString('en-US')

export function frame(t: number) {
  const i = Math.min(marks.length - 2, marks.findLastIndex(m => m[0] <= t))
  const [a, b] = [marks[i], marks[i + 1]]
  const p = Math.min(1, (t - a[0]) / (b[0] - a[0]))
  const g = Math.round(Math.exp(Math.log(a[1]) + (Math.log(b[1]) - Math.log(a[1])) * p))
  const unit = g <= 400 ? 1 : g <= 2000 ? 5 : 15
  const used = Math.round((a[2] + (b[2] - a[2]) * p) * 100)
  const crashed = t >= 22.5
  const say = [
    [0, 'One page. One goroutine.'],
    [3.2, 'That page has four links. So now there are four.'],
    [6.2, 'Each of those finds four more.'],
    [9.2, "And every one of them needs a phone line to download its page."],
    [15, 'A thousand. When one hangs up, its line stays reserved for a while.'],
    [20, 'Five thousand. Memory is completely fine, by the way.'],
    [22.5, "And there isn't a single phone line left."],
  ].findLast(l => (l[0] as number) <= t)![1] as string
  return {
    goroutines: num(g),
    squares: Math.ceil(g / unit),
    unit: unit === 1 ? 'each square is one goroutine' : `each square is ${unit} goroutines`,
    memory: g >= 5000 ? '70 MB' : g >= 1000 ? '21 MB' : g >= 104 ? '12 MB' : 'barely any',
    used,
    held: crashed ? 100 - used : Math.round((a[3] + (b[3] - a[3]) * p) * 100),
    crashed,
    say,
  }
}
