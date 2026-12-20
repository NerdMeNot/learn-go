// One job, killed on a different line four times. 'before' is the queue with nothing but a
// table; 'after' is the same four deaths with a lease, an idempotency key and a worker B.
// Both are pure functions from seconds to what's on screen.
export type Mode = 'before' | 'after'
export type Row = { shown: boolean; now: boolean; middle: string; inbox: string; bad: boolean }
export type Frame = {
  act: string
  who: string
  step: number // the line the worker is on: -1 nowhere yet, 4 past the end
  dead: boolean
  status: 'running' | 'done'
  mails: number
  note: string
  rows: Row[]
  say: string
}

export const steps = ['Call the mail provider', 'Wait for the answer', 'Write “done” in the table', 'Log “sent”']
export const deaths = ['before the call', 'while waiting', 'before writing “done”', 'after writing “done”']

const INTRO = 3, ACT = 6, END_OF_ACTS = INTRO + 4 * ACT
const at = (t: number, lines: [number, string][]) => lines.findLast(l => l[0] <= t)![1]
const where = (t: number) => {
  const k = Math.min(3, Math.floor((t - INTRO) / ACT))
  return { k, u: t - INTRO - k * ACT }
}
const act = (t: number) => (t < INTRO ? 'one job, four lives' : t >= END_OF_ACTS ? 'all four' : `death ${where(t).k + 1} of 4`)

function before(t: number): Frame {
  const { k, u } = where(t)
  const step = t < INTRO ? -1 : Math.min(k, Math.max(0, Math.floor((u - 0.3) / 0.6)))
  return {
    act: act(t),
    who: 'worker A',
    step,
    dead: t >= INTRO && u >= 2.9,
    status: step >= 3 ? 'done' : 'running',
    mails: step >= 1 ? 1 : 0,
    note: '',
    rows: deaths.map((_, i) => ({
      shown: t >= INTRO + i * ACT + 3.4,
      now: t >= INTRO && t < END_OF_ACTS && i === k,
      middle: i === 3 ? 'done' : 'running',
      inbox: i === 0 ? 'nothing' : '1 email',
      bad: i === 0,
    })),
    say: at(t, [
      [0, 'One job: email Ada. We’ll run it four times, and kill the worker on a different line each time.'],
      [3, 'Death one. The worker has the job, and is about to call the mail provider.'],
      [6.1, 'Killed. Nobody was ever called. The table says running, and Ada has nothing.'],
      [9, 'Death two. The request gets out, the email lands, and the worker waits to hear back.'],
      [12.1, 'Killed while waiting. The table says running. Ada has her email.'],
      [15, 'Death three. It hears back. It knows the email went, and it’s one line away from writing that down.'],
      [18.3, 'Killed, and what it knew died with it. The table says running. Ada has her email.'],
      [21, 'Death four. It sends, it hears back, it writes “done”.'],
      [24.2, 'Then it’s killed. This is the only one of the four where the table knows.'],
      [27, 'If the middle column was all you had, could you pick out the Ada with no email?'],
    ]),
  }
}

function after(t: number): Frame {
  const { k, u } = where(t)
  const sentByA = k >= 1 ? 1 : 0
  let who = 'worker A', step = -1, dead = false, mails = 0, note = '', status: Frame['status'] = 'running'
  if (t >= INTRO) {
    if (u < 2.5) {
      step = Math.min(k, Math.floor(u / 0.35))
      dead = u >= 1.4
      mails = step >= 1 ? 1 : 0
      status = step >= 3 ? 'done' : 'running'
    } else if (k === 3) {
      who = 'worker B: nothing to do'
      mails = 1
      status = 'done'
    } else {
      who = 'worker B, attempt 2'
      step = u < 2.9 ? -1 : Math.min(4, Math.floor((u - 2.9) / 0.5))
      mails = step >= 1 ? 1 : sentByA
      status = step >= 3 ? 'done' : 'running'
      if (step >= 1 && sentByA) note = 'seen welcome-1 before. not delivering it again'
    }
  }
  return {
    act: act(t),
    who, step, dead, status, mails, note,
    rows: deaths.map((_, i) => ({
      shown: t >= INTRO + i * ACT + 5,
      now: t >= INTRO && t < END_OF_ACTS && i === k,
      middle: i === 1 || i === 2 ? 'twice' : 'once',
      inbox: '1 email',
      bad: false,
    })),
    say: at(t, [
      [0, 'Same four deaths. Now there’s a lease, a key on every email, and a worker B to clean up.'],
      [3, 'Killed before the call. The lease runs out, B takes over, and sends it for the first time.'],
      [9, 'Killed while waiting. B sends it again. The provider has seen that key, so it delivers nothing.'],
      [15, 'Killed before writing “done”. Same again: B asks, the provider recognises the name, and nothing new lands.'],
      [21, 'Killed after writing “done”. B turns up, sees there’s nothing left to do, and goes home.'],
      [27, 'Four different deaths, one email every time. We never had to find out which death it was.'],
    ]),
  }
}

export const modes: Record<Mode, { end: number; frame: (t: number) => Frame; middle: string; alt: string }> = {
  before: { end: 33, frame: before, middle: 'the table says', alt: 'An animation. The same email job runs four times and the worker is killed on a different line each time. Killed before calling the mail provider: the table says running and Ada has no email. Killed while waiting for the answer: the table says running and Ada has one email. Killed after the answer but before writing done: the table says running and Ada has one email. Killed after writing done: the table says done and Ada has one email.' },
  after: { end: 33, frame: after, middle: 'provider asked', alt: 'An animation of the same four deaths with a lease and an idempotency key. After each death worker B takes over. Killed before the call: B sends the email once. Killed while waiting, or before writing done: B sends again, the provider recognises the key and delivers nothing. Killed after writing done: B has nothing to do. Ada has exactly one email all four times.' },
}
