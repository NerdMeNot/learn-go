// Three scenes drawn the same way: rows of memory boxes, and under them the slices looking at
// them. Each is a pure function from seconds to what's on screen. x is a column, y is in rem.
export type Kind = 'chicken' | 'olives' | 'sam'
type Tone = 'plain' | 'spare' | 'ok' | 'bad'
export type Cell = { text: string; x: number; y: number; o: number; tone: Tone }
export type Bar = { name: string; y: number; len: number; cap: number; o: number; bad: boolean }
export type Label = { text: string; y: number; o: number }
export type Frame = { line: number; cells: Cell[]; bars: Bar[]; labels: Label[]; say: string }
type SceneDef = { end: number; cols: number; height: number; code: string[]; frame: (t: number) => Frame; alt: string }

const clamp = (x: number) => Math.min(1, Math.max(0, x))
const ease = (x: number) => (x < 0.5 ? 2 * x * x : 1 - Math.pow(-2 * x + 2, 2) / 2)
const during = (t: number, from: number, secs: number) => ease(clamp((t - from) / secs))
const at = <T>(t: number, steps: [number, T][]) => steps.findLast(s => s[0] <= t)![1]

function chicken(t: number): Frame {
  const risotto = during(t, 9, 1.2)
  const bird = during(t, 17.5, 1.4)
  const hurt = t >= 18.7
  const y = 1.4
  return {
    line: at(t, [[0, -1], [5, 0], [13.5, 1]]),
    labels: [{ text: 'one row of memory, four boxes', y: 0, o: 1 }],
    cells: [
      { text: 'soup', x: 0, y, o: 1, tone: 'plain' },
      { text: 'bread', x: 1, y, o: 1, tone: 'plain' },
      { text: 'salad', x: 2, y, o: 1, tone: 'plain' },
      { text: 'spare', x: 3, y, o: 1 - risotto, tone: 'spare' },
      { text: 'risotto', x: 3, y: y - 1.2 * (1 - risotto) + 1.2 * bird, o: risotto * (1 - bird), tone: 'ok' },
      { text: 'chicken', x: 3, y: y - 1.2 * (1 - bird), o: bird, tone: 'bad' },
    ],
    bars: [
      { name: 'lunch', y: 4.45, len: 3, cap: 4, o: 1, bad: false },
      { name: 'vegetarian', y: 6.35, len: 4, cap: 4, o: during(t, 9.8, 0.8), bad: hurt },
      { name: 'everyoneElse', y: 8.25, len: 4, cap: 4, o: during(t, 18.3, 0.8), bad: false },
    ],
    say: at(t, [
      [0, "lunch can see three boxes. But its memory has four. There's a spare one on the end."],
      [5, 'First append. It asks one question: is there a spare box? There is!'],
      [9.6, 'So it writes risotto in, and hands back a window that is one box wider.'],
      [13.5, "Second append. It asks lunch the same question. lunch hasn't changed: three wide, four boxes."],
      [17.6, 'So there is a spare box! It is the same box. In goes the chicken.'],
      [21.6, 'Nobody touched vegetarian. It is still looking at box four, like it was told to.'],
    ]),
  }
}

function olives(t: number): Frame {
  const dishes = ['soup', 'bread', 'salad', 'olives']
  const rows = [1.3, 7.6, 13.9]
  const cells: Cell[] = dishes.map((text, x) => ({ text, x, y: rows[0], o: 1, tone: 'plain' as Tone }))
  const house = (row: number, start: number, main: string) => {
    dishes.forEach((text, x) => {
      const p = during(t, start + x * 0.55, 1.3)
      cells.push({ text, x, y: rows[0] + (rows[row] - rows[0]) * p, o: t >= start + x * 0.55 ? 1 : 0, tone: 'plain' })
    })
    const m = during(t, start + 3.3, 1)
    cells.push({ text: main, x: 4, y: rows[row] - 1.1 * (1 - m), o: m, tone: 'ok' })
    cells.push({ text: '+3', x: 5, y: rows[row], o: during(t, start, 0.5), tone: 'spare' })
  }
  house(1, 8.6, 'risotto')
  house(2, 19.8, 'chicken')
  return {
    line: at(t, [[0, -1], [4.6, 0], [16.4, 1]]),
    labels: [
      { text: "lunch's memory: four boxes, all taken", y: 0, o: 1 },
      { text: 'a new row of eight boxes', y: 6.3, o: during(t, 8.4, 0.5) },
      { text: 'another new row of eight', y: 12.6, o: during(t, 19.6, 0.5) },
    ],
    cells,
    bars: [
      { name: 'lunch', y: 4.1, len: 4, cap: 4, o: 1, bad: false },
      { name: 'vegetarian', y: 10.4, len: 5, cap: 6, o: during(t, 12.3, 0.8), bad: false },
      { name: 'everyoneElse', y: 16.7, len: 5, cap: 6, o: during(t, 23.5, 0.8), bad: false },
    ],
    say: at(t, [
      [0, 'Same code. One more line in the text file. Now every box is taken.'],
      [4.6, 'First append, same question: is there a spare box? This time, no.'],
      [8.6, 'So it moves house. It gets a bigger row, copies the four dishes over, and writes risotto in there.'],
      [16.4, 'Second append. It asks lunch, and lunch is still full, over in the old row.'],
      [19.8, 'So it moves house too, to a different new row. The chicken goes in that one.'],
      [25, "Three windows onto three rows. Nobody can see anybody else's dinner."],
    ]),
  }
}

function sam(t: number): Frame {
  const dishes = ['soup', 'bread', 'salad', 'almond cake']
  // The swaps an insertion sort makes on these four, which is what slices.Sort does for so few.
  const swaps = [0, 1, 2, 1, 0]
  const first = 9, each = 2.2, secs = 1.5
  const order = [0, 1, 2, 3] // order[position] = dish
  let moving: { left: number; right: number; p: number } | null = null
  swaps.forEach((i, n) => {
    const s = first + n * each
    if (t >= s + secs) [order[i], order[i + 1]] = [order[i + 1], order[i]]
    else if (t >= s && !moving) moving = { left: order[i], right: order[i + 1], p: during(t, s, secs) }
  })
  const top = 2.6
  const m = moving as { left: number; right: number; p: number } | null
  const inSam = order.indexOf(3) < 3
  const cells: Cell[] = dishes.map((text, d) => {
    let x = order.indexOf(d), y = top
    if (m && d === m.left) { x += m.p; y += 0.75 * Math.sin(Math.PI * m.p) }
    if (m && d === m.right) { x -= m.p; y -= 1.15 * Math.sin(Math.PI * m.p) }
    return { text, x, y, o: 1, tone: d === 3 ? (inSam ? 'bad' : 'plain') : 'plain' }
  })
  return {
    line: at(t, [[0, 0], [4.8, 1]]),
    labels: [{ text: "lunch's memory", y: 0, o: 1 }],
    cells,
    bars: [
      { name: 'lunch', y: 6.2, len: 4, cap: 4, o: 1, bad: false },
      { name: 'sam', y: 8.1, len: 3, cap: 3, o: 1, bad: inSam },
    ],
    say: at(t, [
      [0, "Sam's window is three boxes wide, and we clipped it. The almond cake is safely outside."],
      [4.8, 'Now we print the sign for the door. printBoard gets lunch, and lunch can see all four boxes.'],
      [9, 'It sorts them. Sorting means picking dishes up and putting them in different boxes.'],
      [13.4, 'These boxes. The only ones there are.'],
      [17.8, "Sam's window hasn't moved an inch, and nobody appended anything."],
      [21.8, "But there's an almond cake in it."],
    ]),
  }
}

export const scenes: Record<Kind, SceneDef> = {
  chicken: { end: 28, cols: 4, height: 9.7, frame: chicken,
    code: ['vegetarian := append(lunch, "mushroom risotto")', 'everyoneElse := append(lunch, "roast chicken")'],
    alt: 'An animation. A slice called lunch sees three boxes of a four-box row of memory. The first append writes risotto into the spare fourth box. The second append writes chicken into the same box, so the vegetarian slice now ends in chicken too.' },
  olives: { end: 30, cols: 6, height: 18.2, frame: olives,
    code: ['vegetarian := append(lunch, "mushroom risotto")', 'everyoneElse := append(lunch, "roast chicken")'],
    alt: 'An animation. With olives added, lunch fills all four of its boxes. The first append copies the dishes to a new row of eight boxes and writes risotto there. The second append copies them to another new row and writes chicken there, so neither slice affects the other.' },
  sam: { end: 27, cols: 4, height: 9.6, frame: sam,
    code: ['sam := slices.Clip(lunch[:3])', 'printBoard(lunch)'],
    alt: "An animation. Sam's slice sees the first three of four boxes: soup, bread and salad. A function sorts the four boxes in place. Sam's slice doesn't move, and when the sorting is done it contains almond cake, bread and salad." },
}
