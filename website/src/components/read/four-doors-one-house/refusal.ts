// One refused refund going down through the app and back up, then each door putting the
// refusal into its own words. A pure function from seconds to what's on screen.
export type Stop = { name: string; file: string; does: string; port?: boolean }
export const stops: Stop[] = [
  { name: 'the door', file: 'cmd/http, cmd/cli, cmd/grpc, cmd/kafka', does: 'turns the request into an order and an amount: order 1, $400' },
  { name: 'Refund(ctx, id, amount)', file: 'refunds.Service', does: 'the one method every door calls', port: true },
  { name: 'the rule', file: 'refunds/refunds.go', does: 'the amount is over $0, so it hands Orders.AddRefundIf a rule to run' },
  { name: 'AddRefundIf(ctx, id, amount, decide)', file: 'refunds.Orders', does: "the core's own words for: look at the order, ask me, then save", port: true },
  { name: 'the SQLite adapter', file: 'store/orders.go', does: 'begins a transaction and reads the order: paid $40, refunded $0' },
]
export const says: [number, string][] = [
  [0, 'The $400 refund on a $40 order, one more time. This time we go all the way down and back.'],
  [2, 'The door turns whatever it was sent into an order and an amount.'],
  [4.5, 'Then every door calls the same method.'],
  [7, 'The rule is a few lines in refunds.go. It passes the Orders port a rule to run, and the port does the looking.'],
  [9.5, "That interface belongs to the core. It's written in the core's own words."],
  [12, 'The adapter starts a transaction and reads the order. $40 paid, nothing refunded. Now it asks the rule.'],
  [17, 'The rule says no, and it says it with a TooMuch that carries both numbers.'],
  [20, 'The adapter rolls back. Nothing was paid, nothing was saved.'],
  [22, 'The error travels back up, unchanged.'],
  [25.5, 'At the door, the refusal needs saying out loud, and each door has its own language.'],
  [31.5, 'One refusal, four ways to say it. The core never picked any of them.'],
]
export const doors = [
  { door: 'cmd/http', says: '422', then: 'and the sentence, as the body of the reply' },
  { door: 'cmd/cli', says: 'the sentence on stderr', then: 'and exit status 1' },
  { door: 'cmd/grpc', says: 'FailedPrecondition', then: 'with the sentence as its message' },
  { door: 'cmd/kafka', says: 'a log line, "skipping"', then: 'and the offset is committed, so it never comes back' },
]
export const rowAt = [26, 27.5, 29, 30.5]
export const end = 37

// Where the dot is, as a position among the stops (0 is the door, 4 the adapter).
const legs: [number, number, number, number][] = [
  [0, 2, -1, 0], [2, 4.5, 0, 1], [4.5, 7, 1, 2], [7, 9.5, 2, 3], [9.5, 12, 3, 4],
  [15, 17, 4, 2], [17.5, 20, 2, 4], [20.5, 25.5, 4, 0],
]
const clamp = (x: number) => Math.min(1, Math.max(0, x))
const ease = (x: number) => (x < 0.5 ? 2 * x * x : 1 - Math.pow(-2 * x + 2, 2) / 2)

export function frame(t: number) {
  let pos = -1
  for (const [a, b, from, to] of legs) if (t >= a) pos = from + (to - from) * ease(clamp((t - a) / (b - a)))
  const first = [2, 4.5, 7, 9.5, 12]
  const refused = t >= 15
  return {
    pos,
    refused,
    states: stops.map((_, i) => {
      if (t < first[i]) return 'off'
      if (Math.abs(pos - i) < 0.25) return refused ? 'no' : 'on'
      return 'seen'
    }),
    rows: rowAt.map(at => t >= at),
    say: says.findLast(l => l[0] <= t)![1],
  }
}
