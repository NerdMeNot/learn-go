// The same ten seconds twice: a timeout that kills sh, then a timeout that kills the whole
// process group. Each scene is a pure function of seconds.
export type Kind = 'child' | 'group'
type Proc = { state: 'off' | 'on' | 'dead'; note: string }
type Frame = {
  clock: number // seconds on the agent's clock, sped up
  agent: { state: 'wait' | 'free'; note: string }
  procs: [Proc, Proc, Proc] // sh, tail, grep
  holders: number // how many are holding the pipe open
  group: boolean
  say: string
}

const at = (t: number, lines: [number, string][]) => lines.findLast(l => l[0] <= t)![1]
const clamp = (x: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, x))
const off: Proc = { state: 'off', note: 'not started' }
const dead: Proc = { state: 'dead', note: 'killed' }
const holding: Proc = { state: 'on', note: 'holding the pipe' }

function child(t: number): Frame {
  // 0–9s: things start. 9–13: the clock runs to 10. 13: sh dies. 19–27: the clock runs on to 30.
  const clock = t < 9 ? 0 : t < 19 ? Math.round(clamp((t - 9) / 4, 0, 1) * 10) : 10 + Math.round(clamp((t - 19) / 8, 0, 1) * 20)
  const sh = t < 2 ? off : t >= 13 ? dead : holding
  const kid = t < 5.5 ? off : holding
  return {
    clock,
    agent: { state: 'wait', note: t < 2 ? 'starting a command' : 'waiting for the pipe to close' },
    procs: [sh, kid, kid],
    holders: (sh.state === 'on' ? 1 : 0) + (kid.state === 'on' ? 2 : 0),
    group: false,
    say: at(t, [
      [0, 'Our agent wants to run a command and collect whatever it prints.'],
      [2, 'It starts sh, and hands it a pipe to print into.'],
      [5.5, 'sh starts tail and grep. They inherit the same pipe, so now three programs are holding it.'],
      [9.5, 'tail waits for a new line. The clock runs.'],
      [13, "Ten seconds. The timeout fires, and Go kills the process it started. That's sh, and only sh."],
      [19, 'tail and grep are fine. And they are still holding the pipe.'],
      [23.5, "A pipe isn't closed until everyone lets go of it, so the agent is still waiting."],
    ]),
  }
}

function group(t: number): Frame {
  const clock = t < 6 ? 0 : Math.round(clamp((t - 6) / 4.5, 0, 1) * 10)
  const sh = t < 2 ? off : t >= 11 ? dead : holding
  const kid = t < 3.5 ? off : t >= 11 ? dead : holding
  const free = t >= 14
  return {
    clock,
    agent: free ? { state: 'free', note: 'got its answer: killed after 10 seconds' } : { state: 'wait', note: t < 2 ? 'starting a command' : 'waiting for the pipe to close' },
    procs: [sh, kid, kid],
    holders: (sh.state === 'on' ? 1 : 0) + (kid.state === 'on' ? 2 : 0),
    group: t >= 2,
    say: at(t, [
      [0, 'Same command. This time sh gets a process group of its own.'],
      [3.5, 'tail and grep are born into that group. Same pipe, same three holders.'],
      [7, 'tail waits for a new line. The clock runs.'],
      [11, 'Ten seconds. We kill the group, so all three go at once.'],
      [14, 'Nobody is holding the pipe, so it closes, and the agent gets on with its day.'],
    ]),
  }
}

export const scenes: Record<Kind, { end: number; frame: (t: number) => Frame; alt: string }> = {
  child: { end: 30, frame: child, alt: 'An animation. The agent starts sh, and sh starts tail and grep. All three hold the output pipe open. After ten seconds the timeout kills sh, but tail and grep keep running and keep holding the pipe, so the agent keeps waiting past thirty seconds.' },
  group: { end: 19, frame: group, alt: 'An animation. The agent starts sh in its own process group, and tail and grep join it. After ten seconds the agent kills the group, so all three stop at once, the pipe closes, and the agent carries on.' },
}
