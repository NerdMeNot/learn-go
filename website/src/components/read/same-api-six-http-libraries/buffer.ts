// Sixteen bytes of memory that Fiber writes each request's path into, and a string called
// borrower that is really a view of bytes 8 to 12. A frame is a function of the clock.
export const END = 34
const steps = [
  { at: 1, path: '/borrow/alice', label: 'POST /borrow/alice' },
  { at: 12, path: '/who', label: 'GET /who' },
  { at: 19, path: '/search/pasta', label: 'GET /search/pasta' },
  { at: 27.5, path: '/who', label: 'GET /who' },
]
const PER = 0.3, WINDOW = 6.5

export type Cell = { ch: string; fresh: boolean }
export type Frame = { request: string; cells: Cell[]; window: boolean; value: string; wrong: boolean; say: string }

export const alt = 'A row of sixteen boxes of memory. Alice’s request writes /borrow/alice into them, and the program keeps the name as a view of the five boxes that spell alice. A request for /who overwrites only the first four boxes, so the name still reads alice. Then a request for /search/pasta writes into the same boxes, and pasta lands exactly where alice was. Asked who has Dune, the program answers pasta.'

export function frame(t: number): Frame {
  const chars = Array<string>(16).fill('')
  let request = 'nobody has asked anything yet', active: (typeof steps)[number] | undefined, written = 0
  for (const s of steps) {
    if (t < s.at) break
    const n = Math.min(s.path.length, Math.floor((t - s.at) / PER) + 1)
    for (let i = 0; i < n; i++) chars[i] = s.path[i]
    request = s.label
    active = s
    written = n
  }
  const fresh = active && t < active.at + active.path.length * PER + 1.2 ? written : 0
  const window = t >= WINDOW
  const value = window ? chars.slice(8, 13).join('') : ''
  let say = 'Fiber has a small buffer, and it writes the path of each request into it.'
  if (t >= WINDOW) say = 'borrower = c.Params("name") doesn’t copy those letters. It remembers where they are.'
  if (t >= 12) say = 'Who has Dune? “/who” is short. It only overwrites the start, so alice survives.'
  if (t >= 19) say = 'Now someone searches for pasta. Same buffer, and watch where the word lands.'
  if (t >= 23.3) say = 'Those are the five boxes borrower is looking at.'
  if (t >= 27.5) say = 'So who has Dune? Nobody touched borrower, and Dune is with pasta.'
  return {
    request,
    cells: chars.map((ch, i) => ({ ch, fresh: i < fresh })),
    window, value, wrong: window && value !== 'alice', say,
  }
}
