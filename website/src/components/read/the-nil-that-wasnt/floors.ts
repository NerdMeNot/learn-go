// The error going up through deep/main.go, one function at a time. Level 0 is the bottom.
export type Frame = {
  floor: number // how far up it has got: -1 is before anything happens
  failed: boolean // main has told the user it failed
  say: string
}

const at = <T>(t: number, steps: [number, T][]) => steps.findLast(s => s[0] <= t)![1]

export const end = 32
// Top to bottom, the way they're drawn.
export const floors = [
  { level: 3, fn: 'main', code: 'if err != nil', label: '', type: '', value: 'print "signup failed"' },
  { level: 2, fn: 'signup', code: 'return fmt.Errorf("…%w", err)', label: 'a new error, wrapped around it', type: '*fmt.wrapError', value: 'creating your account: <nil>' },
  { level: 1, fn: 'createAccount', code: 'return sendWelcome(email)', label: 'the type gets filled in here', type: '*EmailError', value: 'nil' },
  { level: 0, fn: 'sendWelcome', code: 'return nil', label: 'just a pointer, no slots yet', type: '', value: 'a nil *EmailError' },
]

export function frame(t: number): Frame {
  return {
    floor: at(t, [[0, -1], [5, 0], [10.5, 1], [17, 2], [22.5, 3]]),
    failed: t >= 25.5,
    say: at(t, [
      [0, 'Your account has been saved. One job left: send the welcome email.'],
      [5, 'The email sends fine, so sendWelcome returns nil. Its return type is a pointer, so this is a nil pointer. All correct.'],
      [10.5, 'createAccount returns an error. So that nil pointer goes into an error’s two slots, and the type gets written down.'],
      [17, 'signup sees an error that isn’t nil, so something must have failed. It wraps it in a proper error message.'],
      [22.5, 'main gets an error. And main knows what to print when there’s an error.'],
      [25.5, 'You’re told the signup failed. Your account is sitting in the database.'],
    ]),
  }
}

export const alt = 'An animation. sendWelcome returns a nil pointer. createAccount returns it as an error, which fills in the type slot with *EmailError while the value stays nil. signup sees a non-nil error and wraps it. main sees an error and tells the user the signup failed, although the account was created.'
