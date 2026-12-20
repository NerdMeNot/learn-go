// Where the phone number goes, twice: in the test with the mock, and in the real program.
// Three boxes, top to bottom. A pure function from seconds to what's on screen.
export type Kind = 'mock' | 'real'
type Tone = 'off' | 'on' | 'good' | 'bad'
type Scene = {
  end: number
  alt: string
  boxes: { title: string; code: string }[]
  moves: [number, number][] // when the phone number travels from box 0 to 1, and from 1 to 2
  fills: { at: number; text: string; tone: Tone }[] // what appears in boxes 1 and 2
  verdict: { at: number; text: string; tone: Tone }
  says: [number, string][]
  lost?: boolean // the travelling number never gets stored
}

export const phoneScenes: Record<Kind, Scene> = {
  mock: {
    end: 28,
    alt: 'An animation. The test writes the phone number 555-0142 into a mock. The service asks the mock for user 1, the mock hands back 555-0142, and the test compares it with 555-0142 and passes. SQLite is never involved.',
    boxes: [
      { title: 'the test', code: 'GetFunc: return User{Phone: "555-0142"}' },
      { title: 'the mock', code: 'Get(ctx, 1)' },
      { title: 'what the test gets back', code: 'New(repo).Find(ctx, 1)' },
    ],
    moves: [[4.5, 7], [14, 16.5]],
    fills: [
      { at: 7, text: "I've been told to say 555-0142", tone: 'on' },
      { at: 16.5, text: 'phone: "555-0142"', tone: 'good' },
    ],
    verdict: { at: 20, text: 'PASS', tone: 'good' },
    says: [
      [0, 'First, the test writes down the answer. The phone number is 555-0142.'],
      [4.5, 'It hands that answer to the mock to look after.'],
      [9.5, 'Then it asks the service for user 1. The service asks the mock. SQLite has not been invited.'],
      [14, 'The mock says 555-0142, because we told it to say 555-0142.'],
      [20, 'Got 555-0142, wanted 555-0142. The number has travelled all the way from the test to the test.'],
    ],
  },
  real: {
    end: 30,
    alt: 'An animation. A real signup sends the phone number 555-0142. The INSERT statement only lists the email column, so the number is dropped and SQLite stores an empty string. Reading the user back returns an empty phone number.',
    lost: true,
    boxes: [
      { title: 'the signup', code: '{"email": "ada@example.com", "phone": "555-0142"}' },
      { title: 'SQLite', code: 'INSERT INTO users (email) VALUES (?)' },
      { title: 'what comes back', code: 'GET /users/1' },
    ],
    moves: [[4.5, 7], [17, 19.5]],
    fills: [
      { at: 10.5, text: "1 | ada@example.com | ''", tone: 'bad' },
      { at: 19.5, text: 'phone: ""', tone: 'bad' },
    ],
    verdict: { at: 23, text: 'the number is gone', tone: 'bad' },
    says: [
      [0, 'Same phone number. This time somebody is really signing up.'],
      [4.5, "It gets as far as the INSERT. Read the INSERT. There's one column in it, and it's email."],
      [10.5, "So SQLite saves the email, and fills in phone with its default, which is ''."],
      [17, 'Reading the user back works perfectly. It faithfully returns nothing.'],
      [23, 'The bug is in a line of SQL, and the mock stood in front of it. No test we have ever runs that line.'],
    ],
  },
}

const clamp = (x: number) => Math.min(1, Math.max(0, x))
const ease = (x: number) => (x < 0.5 ? 2 * x * x : 1 - Math.pow(-2 * x + 2, 2) / 2)

export function frame(kind: Kind, t: number) {
  const s = phoneScenes[kind]
  const [[a0, a1], [b0, b1]] = s.moves
  const leg = t < b0 ? 0 : 1
  const p = leg === 0 ? ease(clamp((t - a0) / (a1 - a0))) : ease(clamp((t - b0) / (b1 - b0)))
  const flying = (t >= a0 && t < a1) || (t >= b0 && t < b1)
  const stage = t >= b0 ? 2 : t >= a0 ? 1 : 0
  return {
    flying,
    leg,
    p,
    chip: s.lost && leg === 1 ? '""' : '555-0142',
    bad: !!s.lost && (leg === 1 || p > 0.6),
    boxes: s.boxes.map((_, i): Tone => (i === 2 && t >= s.verdict.at ? s.verdict.tone : i <= stage ? 'on' : 'off')),
    fills: s.fills.map(f => t >= f.at),
    verdict: t >= s.verdict.at,
    say: s.says.findLast(l => l[0] <= t)![1],
  }
}
