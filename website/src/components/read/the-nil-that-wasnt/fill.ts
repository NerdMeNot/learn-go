// validate returning a nil pointer as an error, and main checking it.
// A pure function from seconds to what's on screen.
export type Frame = {
  line: number // the code line we're on, or -1
  pointer: boolean // `problem` exists
  box: 'none' | 'open' | 'bad' | 'good'
  type: boolean // the type slot says *ValidationError
  value: boolean // the value slot says nil
  check: 'off' | 'asking' | 'bad' | 'good'
  say: string
}

const at = <T>(t: number, steps: [number, T][]) => steps.findLast(s => s[0] <= t)![1]

function problem(t: number): Frame {
  return {
    line: at(t, [[0, -1], [3.5, 1], [8, 2], [12, 3], [21, -1]]),
    pointer: t >= 3.5,
    box: at(t, [[0, 'none'], [12, 'open'], [15, 'bad']]),
    type: t >= 15,
    value: t >= 18,
    check: at(t, [[0, 'off'], [21, 'asking'], [24.5, 'bad']]),
    say: at(t, [
      [0, "You typed gopher@example.com. Let's watch validate check it."],
      [3.5, "problem is a pointer, and it isn't pointing at anything. So far it really is nil."],
      [8, "The email isn't empty, so we skip the if. problem is still nil."],
      [12, 'Now we return it. We promised to return an error, so Go has two slots to fill.'],
      [15, 'First slot: what type is this? problem is a *ValidationError, so Go writes that down.'],
      [18, 'Second slot: what is the value? The value is nil.'],
      [21, 'Back in main: err != nil? That is only false if both slots are empty.'],
      [24.5, "One of them isn't empty. So your signup fails."],
    ]),
  }
}

export const scene = {
    end: 30, frame: problem,
    code: ['func validate(email string) error {', '  var problem *ValidationError', '  if email == "" { … }', '  return problem', '}'],
    bad: 'signup failed: <nil>',
    alt: 'An animation. validate declares a nil pointer called problem and returns it as an error. Go fills in the type slot with *ValidationError and the value slot with nil. The check err != nil is true because the type slot is filled, so the signup fails.',
}
