// The three scenes that share one picture: eight workers and a grid of pages. Each is a pure
// function from seconds to what's on screen, so the server can render the last frame and the
// browser can play the rest.
export type State = 'idle' | 'busy' | 'stuck' | 'home'
export type Frame = {
  workers: { state: State; text: string }[]
  cells: number // how many of the 100 squares are filled
  hole: boolean // the last square is c/hang, still missing
  label: string
  value: string
  note: string
  key?: { down: boolean; times: number }
  flights: { worker: number; p: number }[] // pages on their way from the tray to a worker
  say: string
}
export type Kind = 'hang' | 'ctrlc' | 'context'

const HANG = 5 // worker 6 is the one who picks up c/hang
const eight = <T>(f: (w: number) => T) => Array.from({ length: 8 }, (_, w) => f(w))
const clamp = (x: number) => Math.min(1, Math.max(0, x))
const ease = (x: number) => (x < 0.5 ? 2 * x * x : 1 - Math.pow(-2 * x + 2, 2) / 2)
const at = (t: number, lines: [number, string][]) => lines.findLast(l => l[0] <= t)![1]
const num = (n: number) => Math.round(n).toLocaleString('en-US')

function hang(t: number): Frame {
  const done = Math.round(2600 * ease(clamp((t - 0.6) / 10.4)))
  const waited = at(t, [
    [0, ''], [3, '1 second'], [4.5, '3 seconds'], [6, '5 seconds'], [8, '8 seconds'],
    [15.5, '1 minute'], [17.5, '1 hour'], [19.5, '3 days'], [21.5, 'still ringing'],
  ])
  return {
    workers: eight(w => {
      if (w === HANG && t >= 3) return { state: 'stuck', text: `on the phone with c/hang: ${waited}` }
      if (t >= 10.6 + [0, 0.5, 0.2, 0.9, 0.7, 0, 0.35, 1.1][w]) return { state: 'idle', text: 'waiting for a page' }
      return { state: 'busy', text: 'downloading' }
    }),
    cells: Math.min(99, Math.floor(done / 26)),
    hole: t >= 11,
    label: 'pages downloaded',
    value: num(done),
    note: 'of 2,601',
    flights: [],
    say: at(t, [
      [0, 'Eight workers, three websites, 2,601 pages. Off they go.'],
      [3, 'Worker 6 has just asked for a page called c/hang.'],
      [6.5, 'Everybody else is flying. Worker 6 is still waiting for an answer.'],
      [11.5, "2,600 pages done. There's exactly one left."],
      [15.5, 'So we wait for it.'],
      [19.5, 'And wait.'],
      [21.5, "http.Get has no timeout. Nobody is ever going to tell worker 6 to hang up."],
    ]),
  }
}

function ctrlc(t: number): Frame {
  const left = Math.round(623 * (1 - ease(clamp((t - 4) / 10))))
  const flights: Frame['flights'] = []
  const takers = [0, 3, 6, 1, 4, 7, 2]
  for (let i = 0, s = 0.3; s < 13.6; i++, s += 0.19) {
    const p = (t - s) / 0.5
    if (p >= 0 && p < 1) flights.push({ worker: takers[i % 7], p })
  }
  return {
    workers: eight(w => {
      if (w === HANG) return { state: 'stuck', text: 'on the phone with c/hang' }
      if (t >= 14 + [0, 0.5, 0.2, 0.9, 0.7, 0, 0.35, 1.1][w]) return { state: 'idle', text: 'waiting for a page' }
      return { state: 'busy', text: 'downloading' }
    }),
    cells: Math.ceil(left / 10),
    hole: false,
    label: 'on the tray',
    value: num(left),
    note: left === 1 ? 'page' : 'pages',
    key: { down: (t >= 3 && t < 3.5) || (t >= 18.5 && t < 19), times: t >= 18.5 ? 2 : t >= 3 ? 1 : 0 },
    flights,
    say: at(t, [
      [0, "The crawl is going. 623 pages on the tray, and worker 6 is already on the phone with c/hang."],
      [3, 'You hit Ctrl-C.'],
      [4.6, '"No new pages. Finishing the 623 already queued." And it does. All of them.'],
      [9.5, 'We told them to stop adding pages. We never told them to stop taking them.'],
      [14.5, "Now the tray's empty. Seven workers are waiting for a page, and one is waiting for c/hang."],
      [18.5, 'So you hit Ctrl-C again.'],
      [20.5, 'Nothing.'],
      [22.5, "Go is still catching your Ctrl-C for us. We just aren't listening any more."],
    ]),
  }
}

function context(t: number): Frame {
  const was = ['downloading', 'waiting for its turn', 'downloading', 'picking up a page', 'waiting for its turn', 'on the phone with c/hang', 'downloading', 'waiting for its turn']
  const heard = [4.6, 5.4, 4.9, 4.3, 5.9, 7.6, 6.3, 6.7]
  return {
    workers: eight(w => {
      if (t >= heard[w]) return { state: 'home', text: w === HANG ? 'hung up, gone home' : 'gone home' }
      return { state: w === HANG ? 'stuck' : 'busy', text: was[w] }
    }),
    cells: 63,
    hole: false,
    label: 'on the tray',
    value: '623',
    note: 'pages',
    key: { down: t >= 3.5 && t < 4, times: t >= 3.5 ? 1 : 0 },
    flights: [],
    say: at(t, [
      [0, 'Same moment, same 623 pages, same worker on the phone. But now every one of them is holding the ctx.'],
      [3.5, 'You hit Ctrl-C.'],
      [4.5, 'The context is cancelled. Downloading? Stop. Waiting for your turn? Stop.'],
      [7.6, 'Waiting for a server that is never going to answer? Hang up.'],
      [10.5, "Everyone's home, the 623 pages can stay where they are, and you only had to ask once."],
    ]),
  }
}

export const scenes: Record<Kind, { end: number; frame: (t: number) => Frame; alt: string }> = {
  hang: { end: 27, frame: hang, alt: 'An animation. Eight workers download 2,600 pages. One of them asks for a page called c/hang and waits for an answer that never comes, so the crawl never finishes.' },
  ctrlc: { end: 28, frame: ctrlc, alt: 'An animation. After Ctrl-C the workers keep going until all 623 queued pages are done. Then seven wait for a page and one waits for c/hang. A second Ctrl-C does nothing.' },
  context: { end: 17, frame: context, alt: 'An animation. After Ctrl-C the context is cancelled and all eight workers stop and go home, including the one waiting for c/hang. The queued pages are left alone.' },
}
