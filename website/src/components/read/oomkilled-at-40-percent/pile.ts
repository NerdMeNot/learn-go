// The same upload twice: once with Go's default, once with GOMEMLIMIT. 153 and 303 are from
// the gctrace line in the article, 256 and 220 are the limits. How fast it moves is drawn.
export const END = 30
export const MAX = 320
export const LIVE = 153
export const GOAL = 303
export const LIMIT = 256
export const SOFT = 220

type Row = { live: number; junk: number; goal: number | null; dead: boolean; done: boolean }
const ramp = (t: number, a: number, b: number) => Math.max(0, Math.min(1, (t - a) / (b - a)))

export function frame(t: number) {
  const top: Row = {
    live: LIVE * ramp(t, 1, 4),
    junk: (LIMIT - LIVE) * ramp(t, 9, 12.5),
    goal: t >= 5.8 ? GOAL : null,
    dead: t >= 12.5,
    done: false,
  }
  // second time round: fill up to the soft limit, get cleaned, three times over
  const room = SOFT - LIVE
  let junk = 0
  if (t >= 19 && t < 27.2) {
    const cycle = (t - 19) % 2.75
    junk = room * (cycle < 2.2 ? cycle / 2.2 : 1 - ramp(cycle, 2.2, 2.6))
  }
  const bottom: Row = {
    live: LIVE * ramp(t, 15, 17),
    junk,
    goal: t >= 17.5 ? SOFT : null,
    dead: false,
    done: t >= 27.2,
  }
  let say = 'The upload arrives: the file, a list of its rows, and the unsubscribe list we already had.'
  if (t >= 4) say = 'All together, 153 MB that we really need.'
  if (t >= 5.8) say = "Go's plan: don't bother cleaning up until we've reached about twice that. 303 MB."
  if (t >= 9) say = 'So the rubbish from checking each row just piles up.'
  if (t >= 12.5) say = 'And the limit is 256. Killed, with the cleaner still waiting for 303.'
  if (t >= 15) say = 'Same upload, same code. One environment variable.'
  if (t >= 17.5) say = 'With GOMEMLIMIT=220MiB, the cleaner is due at 220, before we hit the limit.'
  if (t >= 21) say = 'Pile up, clean, pile up, clean.'
  if (t >= 27.2) say = 'More work for the cleaner, and a service that is still alive.'
  return { top, bottom, say }
}
