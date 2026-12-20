// One signup request on its way down to the database, twice: through the layered app and
// through the flat one. A pure function from seconds to what's on screen.
export type Kind = 'layered' | 'flat'
type Stop = { name: string; file: string; does: string; empty?: boolean; at: number }
type Trip = { end: number; stops: Stop[]; says: [number, string][]; alt: string }

export const trips: Record<Kind, Trip> = {
  layered: {
    end: 31,
    alt: 'An animation. A signup request travels through six stops: the handler reads the JSON, then an interface with no code in it, then the service which checks for an email, then another interface with no code in it, then the SQLite repository which runs the INSERT, and finally the database.',
    stops: [
      { at: 2.5, name: 'UserHandler.create', file: 'handler/user.go', does: 'reads the JSON' },
      { at: 6.5, name: 'UserService', file: 'service/user.go', does: 'no code here. which SignUp? check main.go', empty: true },
      { at: 12, name: 'userService.SignUp', file: 'service/user.go', does: "checks there's an email" },
      { at: 16, name: 'UserRepository', file: 'repository/user.go', does: 'no code here. which Create? check main.go', empty: true },
      { at: 20.5, name: 'sqliteRepository.Create', file: 'repository/user.go', does: 'runs the INSERT' },
      { at: 24.5, name: 'SQLite', file: 'app.db', does: 'a new row' },
    ],
    says: [
      [0, "Somebody signs up. Let's follow them down to the database."],
      [2.5, 'First stop, the handler. It reads the JSON. Fair enough.'],
      [6.5, "It calls svc.SignUp, and we've landed on an interface. To find out what runs, you go and read main.go."],
      [12, "Right, it's userService. It checks there's an email, which is one if statement."],
      [16, "Then it calls repo.Create, and that's another interface. Back to main.go you go."],
      [20.5, "It's sqliteRepository. Here, at stop five, is the INSERT."],
      [24.5, 'Six stops, two of them with nothing in them, to put one row in one table.'],
    ],
  },
  flat: {
    end: 19,
    alt: 'An animation. The same signup request travels through three stops: the handler reads the JSON, a method on a struct checks for an email and runs the INSERT, and then the database has a new row.',
    stops: [
      { at: 2.5, name: 'POST /users', file: 'handler.go', does: 'reads the JSON' },
      { at: 6.5, name: 'Users.SignUp', file: 'users.go', does: "checks there's an email, runs the INSERT" },
      { at: 12.5, name: 'SQLite', file: 'app.db', does: 'a new row' },
    ],
    says: [
      [0, 'Same signup, no interfaces.'],
      [2.5, 'The handler reads the JSON.'],
      [6.5, "It calls users.SignUp. That's a method on a struct, so there's one place it can be, and the SQL is in it."],
      [12.5, 'Three stops. You never had to open main.go.'],
    ],
  },
}

const clamp = (x: number) => Math.min(1, Math.max(0, x))
const ease = (x: number) => (x < 0.5 ? 2 * x * x : 1 - Math.pow(-2 * x + 2, 2) / 2)
const TRAVEL = 1.1

export function frame(kind: Kind, t: number) {
  const { stops, says } = trips[kind]
  // -1 is "just arrived, above the first stop"
  let pos = -1
  for (const s of stops) pos += ease(clamp((t - (s.at - TRAVEL)) / TRAVEL))
  const reached = stops.filter(s => t >= s.at).length
  return {
    pos,
    states: stops.map((s, i) => (i >= reached ? 'off' : i === reached - 1 ? (s.empty ? 'ask' : 'on') : s.empty ? 'was-ask' : 'done')),
    reached,
    empty: stops.slice(0, reached).filter(s => s.empty).length,
    say: says.findLast(l => l[0] <= t)![1],
  }
}
