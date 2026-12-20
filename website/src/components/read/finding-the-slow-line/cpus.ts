// What Cpus.astro shows at a given second: the same four CPUs and fifty searches, with the lock
// held for the whole request ('mutex') or only for the copy ('rw'). Drawn, not to scale.
export type Kind = 'mutex' | 'rw'
type Cpu = { state: 'idle' | 'locked' | 'free'; p: number; text: string }
type Frame = { cpus: Cpu[]; line: number; say: string }

// The four parts of a request, as shares of its bar.
export const parts = [
  { name: 'copy', size: 0.22 },
  { name: 'sort', size: 0.48 },
  { name: 'filter', size: 0.16 },
  { name: 'send', size: 0.14 },
]
const partAt = (p: number) => {
  let edge = 0
  for (const x of parts) if (p < (edge += x.size)) return x.name
  return 'send'
}
const said = (t: number, lines: [number, string][]) => lines.findLast(l => l[0] <= t)![1]

// One request at a time. The first is slow enough to follow, the rest speed up a little.
const turns = (() => {
  const out: { cpu: number; from: number; to: number }[] = []
  let at = 3.5, cpu = 0
  for (const d of [11, 3.2, 2.8, 2.6, 2.6, 2.6]) {
    out.push({ cpu, from: at, to: at + d })
    at += d
    cpu = [2, 3, 1, 0][cpu]
  }
  return out
})()

function mutex(t: number): Frame {
  const turn = turns.find(x => t >= x.from && t < x.to)
  const cpus: Cpu[] = [0, 1, 2, 3].map(i => {
    if (turn?.cpu !== i) return { state: 'idle', p: 0, text: 'nothing to do' }
    const p = (t - turn.from) / (turn.to - turn.from)
    return { state: 'locked', p, text: `${partAt(p)}, holding the lock` }
  })
  return {
    cpus,
    line: t < 3.5 ? 50 : 49,
    say: said(t, [
      [0, 'Fifty searches arrive at once. The computer has four CPUs, all ready to go.'],
      [3.5, 'The first search takes the lock. Everyone else has to wait for it.'],
      [7, "It copies, it sorts, it filters, it writes the answer out. It's holding the lock for all of it."],
      [11.2, "CPUs 2, 3 and 4 are free. They'd love to help. They aren't allowed to touch anything."],
      [14.5, 'It lets go, one more gets in, and whoever just got an answer asks again from the back of the line.'],
      [21, 'One search at a time, however many CPUs you buy.'],
    ]),
  }
}

const lanes = [5.2, 6.1, 4.7, 5.6]
function rw(t: number): Frame {
  const start = 3.5
  const cpus: Cpu[] = lanes.map(d => {
    if (t < start) return { state: 'idle', p: 0, text: 'nothing to do' }
    // The first round starts together, so the four read locks can be seen at once.
    const first = d * 1.7
    const p = t - start < first ? (t - start) / first : ((t - start - first) % d) / d
    const part = partAt(p)
    return part === 'copy' ? { state: 'locked', p, text: 'copy, reading' } : { state: 'free', p, text: `${part}, no lock` }
  })
  return {
    cpus,
    line: t < start ? 50 : 46,
    say: said(t, [
      [0, 'Same fifty searches, same four CPUs. The only thing we changed is the lock.'],
      [3.5, 'Four searches take the read lock at the same time. Readers are happy to share.'],
      [7.6, 'Each one holds it just long enough to copy the catalogue, then lets go.'],
      [12.5, 'So the slow part, the sorting, happens on all four CPUs at once.'],
      [19, 'Nobody is napping.'],
    ]),
  }
}

export const scenes: Record<Kind, { end: number; frame: (t: number) => Frame; alt: string }> = {
  mutex: {
    end: 27,
    frame: mutex,
    alt: 'An animation. Fifty searches wait in a line next to four CPUs. One search takes the lock and holds it while it copies, sorts, filters and sends its answer. The other three CPUs sit idle. When it lets go, the next search takes the lock, and there is still only ever one CPU working.',
  },
  rw: {
    end: 24,
    frame: rw,
    alt: 'An animation. The same fifty searches and four CPUs. Four searches take a read lock at the same time, hold it only while they copy the catalogue, and then sort, filter and send with no lock at all. All four CPUs work at once.',
  },
}
