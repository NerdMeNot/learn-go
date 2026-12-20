// One picture, three endings: the api pods on the left, your terminal on the right, and a
// colleague's deploy happening in between. Each scene is a pure function from seconds to
// what's on screen.
export type PodState = 'absent' | 'starting' | 'running' | 'leaving'
export type Line = { text: string; kind?: 'cmd' | 'note' }
export type Frame = {
  pods: { name: string; state: PodState; read: boolean }[]
  watch: { state: 'none' | 'open' | 'shut'; text: string }
  lines: Line[]
  say: string
}
export type Kind = 'pinned' | 'hangup' | 'reconnect'

type Span = [from: number, state: PodState][]
type Pod = { name: string; life: Span; read: [number, number] }
type Def = {
  end: number
  alt: string
  pods: Pod[]
  watch: [number, Frame['watch']][]
  say: [number, string][]
  after: [number, Line][] // lines that aren't a pod's chatter
}

const chatter = ['GET /orders 200', 'GET /healthz 200', 'POST /orders 201', 'GET /products 200']
const KEEP = 8

function lines(d: Def, t: number, prefix: boolean): Line[] {
  const all: [number, Line][] = [...d.after]
  d.pods.forEach((p, n) => {
    const [from, to] = p.read
    const tag = prefix ? `${p.name} | ` : ''
    for (let s = from + 0.4 + n * 0.35, i = n; s < to - 0.5; s += 2.2, i++)
      all.push([s, { text: tag + chatter[i % chatter.length] }])
    if (to < d.end) all.push([to, { text: tag + 'got SIGTERM, shutting down' }])
  })
  return all.filter(l => l[0] <= t).sort((a, b) => a[0] - b[0]).slice(-KEEP).map(l => l[1])
}

const last = <T,>(t: number, xs: [number, T][]) => xs.findLast(x => x[0] <= t)![1]
const NEVER = 999
const open = { state: 'open', text: 'watch: open' } as const
const shut = { state: 'shut', text: 'watch: the server hung up' } as const

const defs: Record<Kind, Def> = {
  pinned: {
    end: 25,
    alt: "An animation. k follows the logs of one pod. A deploy replaces both pods. When the pod k was reading is deleted, the logs end and k exits, even though two new pods are running.",
    pods: [
      { name: 'old-1', life: [[0, 'running'], [12.5, 'leaving'], [14.5, 'absent']], read: [0.6, 12.5] },
      { name: 'old-2', life: [[0, 'running'], [18, 'leaving'], [19.8, 'absent']], read: [NEVER, NEVER] },
      { name: 'new-1', life: [[0, 'absent'], [6.5, 'starting'], [9.5, 'running']], read: [NEVER, NEVER] },
      { name: 'new-2', life: [[0, 'absent'], [14.5, 'starting'], [17.2, 'running']], read: [NEVER, NEVER] },
    ],
    watch: [[0, { state: 'none', text: 'no watch: k asked for a list once' }]],
    say: [
      [0, "k asked which pods exist, picked the first one, and is printing its logs."],
      [6.5, "A colleague deploys. A new pod starts coming up."],
      [9.7, "k doesn't know about it. It asked for the list once, at the start."],
      [12.5, "Then Kubernetes deletes old-1. That pod's logs end, so k has nothing left to do."],
      [14.6, "k exits. Status 0. As far as it's concerned, that went great."],
      [19.8, "Two perfectly good pods are running, and you're looking at a prompt."],
    ],
    after: [
      [0, { text: '$ k logs api', kind: 'cmd' }],
      [0.5, { text: 'following api-old-1', kind: 'note' }],
      [14.3, { text: '$', kind: 'cmd' }],
    ],
  },
  hangup: {
    end: 31,
    alt: "An animation. k has a watch open and reads both pods. The API server ends the watch, but the logs keep printing so nothing looks wrong. Then a deploy happens, k is never told about the new pods, and it exits when the old pods are deleted.",
    pods: [
      { name: 'old-1', life: [[0, 'running'], [21.5, 'leaving'], [23.2, 'absent']], read: [0.6, 21.5] },
      { name: 'old-2', life: [[0, 'running'], [24.5, 'leaving'], [26, 'absent']], read: [0.6, 24.5] },
      { name: 'new-1', life: [[0, 'absent'], [16.5, 'starting'], [19, 'running']], read: [NEVER, NEVER] },
      { name: 'new-2', life: [[0, 'absent'], [21.8, 'starting'], [23.8, 'running']], read: [NEVER, NEVER] },
    ],
    watch: [[0, open], [6.5, shut]],
    say: [
      [0, "k has a watch open, and it's reading both pods."],
      [6.5, "After a while, the API server ends the watch. Nothing is printed."],
      [11, "The logs keep coming, because those are separate connections. It all looks fine."],
      [16.5, "A colleague deploys. New pods come up, and there's nobody left to tell k."],
      [21.5, "The old pods are deleted one by one, and their logs end with them."],
      [26, "When the last one ends, k exits. Status 0. It's the first bug again, on a delay."],
    ],
    after: [
      [0, { text: '$ k logs api', kind: 'cmd' }],
      [25.6, { text: '$', kind: 'cmd' }],
    ],
  },
  reconnect: {
    end: 31,
    alt: "An animation of the same events with the fix. When the API server ends the watch, k opens another one. So when the deploy happens it hears about both new pods and starts printing their logs as the old ones shut down.",
    pods: [
      { name: 'old-1', life: [[0, 'running'], [21.5, 'leaving'], [23.2, 'absent']], read: [0.6, 21.5] },
      { name: 'old-2', life: [[0, 'running'], [24.5, 'leaving'], [26, 'absent']], read: [0.6, 24.5] },
      { name: 'new-1', life: [[0, 'absent'], [16.5, 'starting'], [19, 'running']], read: [19.2, NEVER] },
      { name: 'new-2', life: [[0, 'absent'], [21.8, 'starting'], [23.8, 'running']], read: [24, NEVER] },
    ],
    watch: [[0, open], [6.5, shut], [9.5, { state: 'open', text: 'watch: open again' }]],
    say: [
      [0, "Same pods, same watch."],
      [6.5, "Same hang-up."],
      [9.5, "But now the watch is inside a loop, so a second later k just opens another one."],
      [16.5, "A colleague deploys. new-1 comes up, the watch says so, and k starts reading it."],
      [21.5, "An old pod leaves, a new one arrives, and your terminal carries on."],
      [26, "Both pods have been replaced, and you didn't touch anything."],
    ],
    after: [[0, { text: '$ k logs api', kind: 'cmd' }]],
  },
}

function frame(kind: Kind, t: number): Frame {
  const d = defs[kind]
  return {
    pods: d.pods.map(p => {
      const state = last(t, p.life)
      return { name: `api-${p.name}`, state, read: state !== 'absent' && t >= p.read[0] && t < p.read[1] }
    }),
    watch: last(t, d.watch),
    lines: lines(d, t, kind !== 'pinned'),
    say: last(t, d.say),
  }
}

export const scenes = Object.fromEntries(
  (Object.keys(defs) as Kind[]).map(k => [k, { end: defs[k].end, alt: defs[k].alt, frame: (t: number) => frame(k, t) }]),
) as Record<Kind, { end: number; alt: string; frame: (t: number) => Frame }>

export const label: Record<PodState, string> = { absent: '', starting: 'starting', running: 'running', leaving: 'being deleted' }
export const ROWS = KEEP
