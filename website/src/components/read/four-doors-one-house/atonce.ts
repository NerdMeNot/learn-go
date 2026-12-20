// Two requests for the same $40, at the same moment, twice: with looking and paying as two
// steps, and with them as one. A pure function from seconds to what's on screen.
export type Kind = 'two-steps' | 'one-step'
type Line = { at: number; text: string; tone?: 'ok' | 'bad' | 'wait'; until?: number }
type Scene = { end: number; alt: string; who: [Line[][], Line[][]]; rows: number[]; bad?: number; turn?: [number, string][]; says: [number, string][] }

export const scenes: Record<Kind, Scene> = {
  'two-steps': {
    end: 30,
    alt: 'An animation. The website and the warehouse both want to refund the same $40 order. The website looks and sees $40 left. Before it pays, the warehouse looks and also sees $40 left. Both decide the refund is allowed. The website pays $40, then the warehouse pays $40. $80 has gone out on a $40 order.',
    rows: [16, 20],
    bad: 20,
    who: [
      [[{ at: 4, text: '$40 left' }], [{ at: 11.5, text: 'allowed', tone: 'ok' }], [{ at: 16, text: 'paid $40', tone: 'ok' }]],
      [[{ at: 7.5, text: '$40 left' }], [{ at: 12.5, text: 'allowed', tone: 'ok' }], [{ at: 20, text: 'paid $40', tone: 'bad' }]],
    ],
    says: [
      [0, 'One $40 order. The customer and the warehouse both ask for the $40 back, at once.'],
      [4, 'The website looks. There is $40 left.'],
      [7.5, 'Before it has paid anything, the warehouse looks. There is $40 left.'],
      [11.5, 'So the rule says yes to both of them. And both times, it is right.'],
      [16, 'The website pays.'],
      [20, 'And the warehouse pays, because of something that was true a moment ago.'],
      [24.5, '$80 out, on a $40 order. The rule ran both times.'],
    ],
  },
  'one-step': {
    end: 29,
    alt: 'An animation. The same two requests, but looking and paying are now one step. The website takes its turn first and the warehouse waits. The website sees $40 left, is allowed, and pays $40. Only then does the warehouse look. It sees $0 left and is refused. $40 has gone out on a $40 order.',
    rows: [12],
    turn: [[3.5, "the website's turn"], [16, "the warehouse's turn"], [24, '']],
    who: [
      [[{ at: 5.5, text: '$40 left' }], [{ at: 9, text: 'allowed', tone: 'ok' }], [{ at: 12, text: 'paid $40', tone: 'ok' }]],
      [[{ at: 4.5, text: 'waiting', tone: 'wait', until: 17 }, { at: 17, text: '$0 left' }], [{ at: 20.5, text: 'no', tone: 'bad' }], []],
    ],
    says: [
      [0, 'Same order, same two, same moment. But now looking and paying are one step.'],
      [3.5, 'The website got there first, so it has a turn. The warehouse waits.'],
      [9, 'It looks, asks the rule, and pays. Nobody can get in between.'],
      [16, "Now it's the warehouse's turn. It looks, and there is $0 left."],
      [20.5, 'So the rule says no.'],
      [24, '$40 out, on a $40 order.'],
    ],
  },
}

export const steps = ['look', 'ask the rule', 'pay']

export function frame(kind: Kind, t: number) {
  const s = scenes[kind]
  return {
    cells: s.who.map(actor => actor.map(lines => {
      const l = lines.findLast(l => l.at <= t && (l.until === undefined || t < l.until))
      return { text: l?.text ?? '', tone: l?.tone ?? '' }
    })),
    rows: s.rows.map(at => t >= at),
    out: s.rows.filter(at => t >= at).length * 40,
    bad: s.bad !== undefined && t >= s.bad,
    turn: s.turn?.findLast(l => l[0] <= t)?.[1] ?? '',
    say: s.says.findLast(l => l[0] <= t)![1],
  }
}
