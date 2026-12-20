// The life, death and second life of a three-second password reset token, when the diary says "ex 3".
export type Frame = {
  up: boolean
  key: boolean // is the token in memory?
  left: number // 0..1 of its three seconds left
  back: boolean // it's back from the dead
  diary: boolean
  reading: boolean
  asked: boolean // someone has typed get reset-token after the restart
  say: string
}

const clamp = (x: number) => Math.min(1, Math.max(0, x))
const at = (t: number, lines: [number, string][]) => lines.findLast(l => l[0] <= t)![1]

export const end = 34
export function frame(t: number): Frame {
  const first = t >= 4 && t < 13
  const second = t >= 23
  return {
    up: t < 17.5 || t >= 22,
    key: first || second,
    left: first ? 1 - clamp((t - 7) / 6) : 1,
    back: second,
    diary: t >= 4,
    reading: t >= 22,
    asked: t >= 28,
    say: at(t, [
      [0, 'Our server is running, with nothing in memory and nothing in its diary.'],
      [4, 'Somebody asks for a password reset. The token goes into memory for three seconds, and the command goes into the diary.'],
      [13, 'Three seconds pass. The token is gone, as promised. Look at the diary, though. It hasn’t changed.'],
      [17.5, 'kill -9. Everything in memory is gone. The diary is a file, so it isn’t.'],
      [22, 'We start again and do what the diary says: make this token, and let it last three seconds. Starting now.'],
      [28, 'The expired reset link works again.'],
    ]),
  }
}
