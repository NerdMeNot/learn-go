// A thousand requests, one cache key and a database with room for a hundred. Three scenes
// share this picture. Each is a pure function from seconds to what's on screen.
export const PEOPLE = 1000
const COLS = 40

// What a request's square is doing.
export const ABSENT = 0, HERE = 1, WAITING = 2, SERVED = 3, ERROR = 4, STUCK = 5, ASKING = 6
// What a database connection is doing.
export const FREE = 0, BUSY = 1, DEAD = 2

export type Frame = {
  clock: string
  note: { state: 'fresh' | 'old'; until: string }
  people: Uint8Array
  slots: Uint8Array
  served: number
  waiting: number
  errors: number
  db: string
  // dots between a person and the database: p runs 0..1, back means towards the person
  flights: { person: number; p: number; back: boolean }[]
  say: string
}
export type Kind = 'herd' | 'flight' | 'stuck'

const clamp = (x: number) => Math.min(1, Math.max(0, x))
const ease = (x: number) => (x < 0.5 ? 2 * x * x : 1 - Math.pow(-2 * x + 2, 2) / 2)
const at = (t: number, lines: [number, string][]) => lines.findLast(l => l[0] <= t)![1]
const num = (n: number) => Math.round(n).toLocaleString('en-US')

// The order people notice things in: shuffled, and the same on every run.
const order = (() => {
  const a = Array.from({ length: PEOPLE }, (_, i) => i)
  let s = 7
  for (let i = a.length - 1; i > 0; i--) {
    s = (s * 48271) % 2147483647
    const j = s % (i + 1)
    ;[a[i], a[j]] = [a[j], a[i]]
  }
  return a
})()

const FIRST = 7 * COLS + 9 // the person who goes to ask, when only one does
const far = Array.from({ length: PEOPLE }, (_, i) => Math.hypot((i % COLS) - 9, Math.floor(i / COLS) - 7))
const FARTHEST = Math.max(...far)

function counts(people: Uint8Array) {
  let served = 0, waiting = 0, errors = 0
  for (const s of people) {
    if (s === SERVED) served++
    else if (s === ERROR) errors++
    else if (s === WAITING || s === STUCK || s === ASKING) waiting++
  }
  return { served, waiting, errors }
}

function herd(t: number): Frame {
  const people = new Uint8Array(PEOPLE)
  const slots = new Uint8Array(100)
  const flights: Frame['flights'] = []
  let asked = 0
  if (t < 9) {
    const n = Math.round(PEOPLE * ease(clamp((t - 3.2) / 2.6)))
    for (let k = 0; k < n; k++) people[order[k]] = SERVED
  } else {
    people.fill(HERE)
    const first = Math.round(100 * ease(clamp((t - 12.8) / 3.2)))
    const rest = Math.round(900 * ease(clamp((t - 17) / 4)))
    asked = first + rest
    const home = t >= 22.2
    for (let k = 0; k < asked; k++) people[order[k]] = k >= 100 ? ERROR : home ? SERVED : WAITING
    if (!home) slots.fill(BUSY, 0, first)
    for (let k = 0; k < 14; k++) {
      const p = (t - 12.8 - k * 0.22) / 0.8
      if (p >= 0 && p < 1) flights.push({ person: order[k * 7], p, back: false })
      const b = (t - 22.2 - k * 0.05) / 0.8
      if (b >= 0 && b < 1) flights.push({ person: order[k * 7], p: b, back: true })
    }
  }
  const refused = Math.max(0, asked - 100)
  return {
    clock: t < 9 ? '9:59' : '10:00',
    note: t < 9 ? { state: 'fresh', until: 'expires 10:00' } : t < 23 ? { state: 'old', until: 'expired' } : { state: 'fresh', until: 'expires 11:00' },
    people, slots, flights, ...counts(people),
    db: asked ? `${num(asked)} ${asked === 1 ? 'query' : 'queries'}, ${num(refused)} refused` : 'no queries',
    say: at(t, [
      [0, '9:59. The answer for product 42 is in the cache, good until ten.'],
      [3.2, 'A thousand requests arrive. Every one is served from the cache. The database does nothing at all.'],
      [9, 'Ten o\'clock. Another thousand requests, and the key has just expired.'],
      [12.6, 'Each of them sees that, so each of them goes to the database.'],
      [17, 'It has room for a hundred. Everybody after that is told "too many connections".'],
      [22.2, 'The lucky hundred come back with the answer. It\'s $19.99.'],
      [26, 'Nine hundred error pages, to fetch a value we already had.'],
    ]),
  }
}

function flight(t: number): Frame {
  const people = new Uint8Array(PEOPLE).fill(HERE)
  const slots = new Uint8Array(100)
  const flights: Frame['flights'] = []
  const wait = FARTHEST * ease(clamp((t - 9) / 4.5))
  const got = FARTHEST * ease(clamp((t - 18.2) / 2.8))
  for (let i = 0; i < PEOPLE; i++) {
    if (t >= 18.2 && far[i] <= got) people[i] = SERVED
    else if (t >= 9 && far[i] <= wait && i !== FIRST) people[i] = WAITING
  }
  if (t >= 4 && t < 18.2) people[FIRST] = ASKING
  if (t >= 4 && t < 5.8) flights.push({ person: FIRST, p: ease((t - 4) / 1.8), back: false })
  if (t >= 5.8 && t < 15.4) slots[0] = BUSY
  if (t >= 15.4 && t < 17.4) flights.push({ person: FIRST, p: ease((t - 15.4) / 2), back: true })
  return {
    clock: '10:00',
    note: t < 17.4 ? { state: 'old', until: 'expired' } : { state: 'fresh', until: 'expires 11:00' },
    people, slots, flights, ...counts(people),
    db: t < 5.8 ? 'no queries' : '1 query, 0 refused',
    say: at(t, [
      [0, 'Same ten o\'clock. Same expired key. Same thousand requests.'],
      [4, 'The first one to notice goes to ask the database.'],
      [9, 'The other 999 see that a query for this key is already running. So they wait for it.'],
      [15.4, 'One answer comes back.'],
      [18.2, 'And every request gets a copy of it.'],
      [22, 'A thousand responses, one query.'],
    ]),
  }
}

function stuck(t: number): Frame {
  const people = new Uint8Array(PEOPLE)
  const slots = new Uint8Array(100)
  const flights: Frame['flights'] = []
  const waves = [8, 9.8, 11.6, 13.4, 15.2]
  let here = t >= 1.5 ? 1 : 0, wave = 0
  waves.forEach((w, i) => {
    if (t < w) return
    wave = i + 1
    here = Math.round(Math.max(here, i * 200 + 200 * ease(clamp((t - w) / 0.9))))
  })
  const red = t >= 21
  if (t >= 1.5) people[FIRST] = red ? STUCK : ASKING
  for (let k = 0, left = here - 1; left > 0 && k < PEOPLE; k++) {
    if (k === FIRST) continue
    people[k] = red ? STUCK : WAITING
    left--
  }
  if (t >= 1.5 && t < 3.3) flights.push({ person: FIRST, p: ease((t - 1.5) / 1.8), back: false })
  if (t >= 3.3) slots[0] = t < 5 ? BUSY : DEAD
  if (t >= 28.6 && t < 29.6) slots[1] = BUSY
  if (t >= 27.6 && t < 28.6) flights.push({ person: -1, p: ease(t - 27.6), back: false })
  if (t >= 29.6 && t < 30.6) flights.push({ person: -1, p: ease(t - 29.6), back: true })
  const secs = t < 18.5 ? wave / 2 : 2.5 + 5.5 * ease(clamp((t - 18.5) / 2.5))
  return {
    clock: `after ${secs.toFixed(1)}s`,
    note: { state: 'old', until: 'expired' },
    people, slots, flights, ...counts(people),
    db: t < 3.3 ? 'no queries' : t < 30.6 ? '1 query, still running' : 'asked by hand: $19.99',
    say: at(t, [
      [0, 'Ten o\'clock again, with singleflight. One request goes to the database.'],
      [5, "But the connection they were given is dead. No answer comes back, and no error either."],
      [9.8, 'More requests arrive. A query is already on its way, so they do the polite thing and wait.'],
      [15.2, 'Two and a half seconds in, and there are a thousand of them.'],
      [18.5, "Let's give it a while."],
      [21, 'Eight seconds. Not one request has been answered.'],
      [24.3, 'And look at the database. Ninety-nine of its hundred connections are free.'],
      [27.6, 'Ask it the same question by hand...'],
      [30.6, "...and it answers. The database is fine. The endpoint is down because everybody's being polite."],
    ]),
  }
}

export const scenes: Record<Kind, { end: number; frame: (t: number) => Frame; alt: string }> = {
  herd: { end: 32, frame: herd, alt: 'An animation. At 9:59 a thousand requests are served from the cache and the database gets no queries. At 10:00 the cached value expires, all thousand requests go to the database at once, it takes a hundred and refuses the other nine hundred, which become error pages.' },
  flight: { end: 27, frame: flight, alt: 'An animation. A cached value has expired and a thousand requests want it. One of them goes to the database while the other 999 wait. One answer comes back and all thousand are served, from a single query.' },
  stuck: { end: 37, frame: stuck, alt: 'An animation. One request goes to the database and its query never returns. A thousand requests pile up waiting for that one query. After eight seconds none has been served, although 99 of the database’s 100 connections are free and the same query sent by hand is answered.' },
}
