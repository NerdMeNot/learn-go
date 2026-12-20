// The same $400 walking into the same house, twice: once with the rule standing in the HTTP
// door, once with the rule moved inside. A pure function from seconds to what's on screen.
export type Kind = 'doorway' | 'inside'
type Walk = { door: 0 | 1; start: number; arrive: number; leave: number; to: number; stopped: boolean }
type House = { end: number; alt: string; cliAt: number; walks: Walk[]; says: [number, string][] }

const OUT = 11
export const houses: Record<Kind, House> = {
  doorway: {
    end: 29,
    cliAt: 12.5,
    alt: 'An animation. A house with the refunds table inside it. At first it has one door, HTTP, and the rule stands just inside that door. A request for $400 comes in, meets the rule and is turned away. Then a second door is added, for the CLI, with no rule behind it. The same $400 comes in through the new door and walks all the way to the refunds table.',
    walks: [
      { door: 0, start: 3.5, arrive: 6.5, leave: 10, to: 37.5, stopped: true },
      { door: 1, start: 16.5, arrive: 21, leave: 99, to: 64, stopped: false },
    ],
    says: [
      [0, 'An order for $40. One way in, and your rule is standing in it.'],
      [3.5, 'Somebody asks for $400 back, over HTTP.'],
      [6.5, 'They meet the rule. The answer is no.'],
      [12.5, 'Then support wants a CLI. So we cut a second door into the wall.'],
      [16.5, 'Same $400, same order, new door.'],
      [21, 'It walks all the way to the money.'],
      [24, "The rule didn't fail. Nobody asked it."],
    ],
  },
  inside: {
    end: 26,
    cliAt: 0,
    alt: 'An animation. The same house with two doors, HTTP and CLI, but the rule now stands inside, in front of the refunds table. A request for $400 comes in over HTTP and is turned away by the rule. Then $400 comes in from the CLI and is turned away by the same rule.',
    walks: [
      { door: 0, start: 3.5, arrive: 6.5, leave: 10, to: 37.5, stopped: true },
      { door: 1, start: 12.5, arrive: 15.5, leave: 19, to: 37.5, stopped: true },
    ],
    says: [
      [0, 'Same house, same two doors. The rule has moved inside, in front of the money.'],
      [3.5, '$400 back, over HTTP.'],
      [6.5, 'No.'],
      [12.5, '$400 back, from the CLI.'],
      [15.5, 'Also no. Same rule, same line of code.'],
      [20, "It doesn't matter which door you use. There's one way to the money."],
    ],
  },
}

const clamp = (x: number) => Math.min(1, Math.max(0, x))
const ease = (x: number) => (x < 0.5 ? 2 * x * x : 1 - Math.pow(-2 * x + 2, 2) / 2)

export function frame(kind: Kind, t: number) {
  const h = houses[kind]
  let token = { x: OUT, door: 0, show: 0, no: false }
  let no = false
  let paid = false
  for (const w of h.walks) {
    if (t < w.start - 0.5 || t >= w.leave + 1.6) continue
    const back = ease(clamp((t - w.leave) / 1.4))
    const there = ease(clamp((t - w.start) / (w.arrive - w.start)))
    const x = OUT + (w.to - OUT) * there * (1 - back)
    const show = clamp((t - (w.start - 0.5)) / 0.5) * (1 - clamp((t - w.leave - 1) / 0.5))
    if (!w.stopped && t >= w.arrive) { paid = true; continue }
    token = { x, door: w.door, show, no: w.stopped && t >= w.arrive }
    no = w.stopped && t >= w.arrive && t < w.leave
  }
  return {
    token, no, paid,
    cli: h.cliAt === 0 ? 1 : ease(clamp((t - h.cliAt) / 1)),
    say: h.says.findLast(l => l[0] <= t)![1],
  }
}
