// Five servers, playing out one of the runs in the article. Each scene is a pure function
// from seconds to what's on screen, so the server can render the last frame and the browser
// can play the rest.
type Flag = 'on' | 'off'
type Line = { term: number; value: Flag; safe: boolean }
export type Node = {
  role: 'follower' | 'leader' | 'asking' | 'dead'
  tag: string
  flag?: Flag // drawn big, for the servers that only hold a value
  diary?: Line[] // drawn as lines, for the servers that keep a diary
  lit: boolean
}
export type Msg = { from: number; to: number; p: number; text: string; tone: 'a' | 'b' | 'plain' }
export type Frame = {
  nodes: Node[] // n1 to n5
  msgs: Msg[]
  cut: boolean
  log: string // what you typed, or what a server said back
  tone: 'a' | 'b' | 'plain'
  say: string
}
export type Kind = 'crossing' | 'trust' | 'diary' | 'reboot' | 'refused'

const clamp = (x: number) => Math.min(1, Math.max(0, x))
const at = <T>(t: number, steps: [number, T][]) => steps.findLast(s => s[0] <= t)![1]
const five = <T>(f: (id: number) => T) => [1, 2, 3, 4, 5].map(f)
const tone = (v: Flag) => (v === 'off' ? 'a' : 'b') as 'a' | 'b'

// messages in flight: [leaves, arrives, from, to, text, tone]
type Flight = [number, number, number, number, string, Msg['tone']]
const flying = (t: number, list: Flight[]): Msg[] =>
  list
    .filter(([a, b]) => t >= a && t < b)
    .map(([a, b, from, to, text, tone]) => ({ from, to, p: clamp((t - a) / (b - a)), text, tone }))

function crossing(t: number): Frame {
  // the arrival times from the run, in milliseconds. one millisecond is 0.8s here.
  const s = (ms: number) => 3 + (ms - 100) * 0.8
  const arrivals: [number, number, number, Flag][] = [
    [106, 1, 3, 'off'], [108, 5, 4, 'on'], [110, 5, 1, 'on'], [114, 1, 4, 'off'],
    [115, 1, 2, 'off'], [115, 1, 5, 'off'], [115, 5, 3, 'on'], [117, 5, 2, 'on'],
  ]
  const flag = (id: number): Flag => {
    let v: Flag = 'on'
    if (id === 1 && t >= s(100)) v = 'off'
    for (const [ms, , to, value] of arrivals) if (to === id && t >= s(ms)) v = value
    return v
  }
  return {
    nodes: five(id => ({
      role: 'follower',
      tag: '',
      flag: flag(id),
      lit: (id === 1 && t >= s(100) && t < s(104)) || (id === 5 && t >= s(102) && t < s(106)),
    })),
    msgs: flying(t, arrivals.map(([ms, from, to, v]) => [s(from === 1 ? 100 : 102), s(ms), from, to, v, tone(v)])),
    cut: false,
    ...at(t, [
      [0, { log: '', tone: 'plain' as const }],
      [s(100), { log: 'you, to n1: turn new_checkout off', tone: 'a' as const }],
      [s(102), { log: 'the deploy script, to n5: turn new_checkout on', tone: 'b' as const }],
      [s(118), { log: 'every message has arrived', tone: 'plain' as const }],
    ]),
    say: at(t, [
      [0, 'Five servers, one feature flag. It starts on.'],
      [s(100), 'You turn it off on n1, and n1 tells everybody. A moment later, a deploy script turns it on at n5.'],
      [s(108), 'Both messages are now racing to every server. Whichever arrives last wins.'],
      [s(114.5), "For n5, the last one is yours. For n1, it's the script's. They've swapped."],
      [s(118), 'Nothing is in flight, nothing was lost, nothing crashed. And they will disagree forever.'],
    ]),
  }
}

function trust(t: number): Frame {
  const node = (id: number): Node => {
    if (id <= 2) {
      const off = id === 1 ? t >= 12.5 && t < 22.2 : t >= 15 && t < 22.6
      if (id === 1) return { role: t < 22.2 ? 'leader' : 'follower', tag: t < 22.2 ? 'leader, term 1' : 'term 3', flag: off ? 'off' : 'on', lit: t >= 12.5 && t < 14 }
      return { role: 'follower', tag: t < 22.6 ? 'term 1' : 'term 3', flag: off ? 'off' : 'on', lit: false }
    }
    if (id === 4 && t >= 4.5) return t < 7 ? { role: 'asking', tag: 'vote for me', flag: 'on', lit: false } : { role: 'leader', tag: 'leader, term 3', flag: 'on', lit: false }
    return { role: 'follower', tag: t < 6 ? 'term 1' : 'term 3', flag: 'on', lit: false }
  }
  return {
    nodes: five(node),
    msgs: flying(t, [
      [4.6, 5.8, 4, 3, 'vote?', 'plain'], [4.6, 5.8, 4, 5, 'vote?', 'plain'],
      [5.9, 7, 3, 4, 'yes', 'a'], [5.9, 7, 5, 4, 'yes', 'a'],
      [13.5, 15, 1, 2, 'off', 'a'],
      [20.5, 22.2, 4, 1, 'on', 'b'], [20.5, 22.6, 4, 2, 'on', 'b'],
    ]),
    cut: t >= 2.5 && t < 19.5,
    ...at(t, [
      [0, { log: '', tone: 'plain' as const }],
      [11, { log: 'you, to n1: turn new_checkout off', tone: 'plain' as const }],
      [12.5, { log: 'n1: ok, new_checkout is off', tone: 'a' as const }],
      [23, { log: 'is new_checkout on?  yes. on all five.', tone: 'b' as const }],
    ]),
    say: at(t, [
      [0, 'n1 is the leader. Everything is fine.'],
      [2.5, 'The network breaks. n1 and n2 can talk to each other, and so can the other three.'],
      [4.5, "The three can't hear n1, so they do what we taught them. n4 asks for votes, and gets them."],
      [8, 'Nobody has told n1. There are now two leaders, and both are following the rules.'],
      [11, 'You happen to be connected to n1. You turn the flag off, and it says ok.'],
      [15.5, 'It is off, too. On two servers. On the wrong side of the break.'],
      [19.5, 'Then somebody fixes the network. n1 hears from a leader with a higher term, and obeys.'],
      [23, 'Your change is gone. Nobody turned the flag back on, and it is on.'],
    ]),
  }
}

const on0: Line = { term: 0, value: 'on', safe: true }
const off = (term: number, safe: boolean): Line => ({ term, value: 'off', safe })

function diary(t: number): Frame {
  const node = (id: number): Node => {
    if (id <= 2) {
      let d = [on0]
      if (t >= (id === 1 ? 8.5 : 10.3) && t < (id === 1 ? 23.6 : 24)) d = [on0, off(1, false)]
      if (t >= (id === 1 ? 23.6 : 24)) d = [on0, off(2, true)]
      if (id === 1) return { role: t < 23.6 ? 'leader' : 'follower', tag: t < 23.6 ? 'leader, term 1' : 'term 2', diary: d, lit: t >= 8.5 && t < 10 }
      return { role: 'follower', tag: t < 24 ? 'term 1' : 'term 2', diary: d, lit: false }
    }
    const got = id === 5 ? 16.5 : 18
    let d = [on0]
    if (t >= got) d = [on0, off(2, t >= (id === 5 ? 19.5 : 20.3))]
    if (id === 5) return t < 4 ? { role: 'follower', tag: 'term 1', diary: d, lit: false }
      : t < 5.2 ? { role: 'asking', tag: 'vote for me', diary: d, lit: false }
      : { role: 'leader', tag: 'leader, term 2', diary: d, lit: t >= 16.5 && t < 18 }
    return { role: 'follower', tag: t < 4.8 ? 'term 1' : 'term 2', diary: d, lit: false }
  }
  return {
    nodes: five(node),
    msgs: flying(t, [
      [9, 10.3, 1, 2, 'off', 'a'], [10.6, 11.8, 2, 1, 'got it', 'plain'],
      [16.7, 18, 5, 3, 'off', 'a'], [16.7, 18, 5, 4, 'off', 'a'],
      [18.2, 19.5, 3, 5, 'got it', 'plain'], [18.2, 19.5, 4, 5, 'got it', 'plain'],
      [22, 23.6, 5, 1, 'on, off', 'a'], [22, 24, 5, 2, 'on, off', 'a'],
    ]),
    cut: t >= 2.5 && t < 21.5,
    ...at(t, [
      [0, { log: '', tone: 'plain' as const }],
      [7.5, { log: 'you, to n1: turn new_checkout off', tone: 'plain' as const }],
      [12.3, { log: "n1: sorry, I can't promise that. only 2 of us have written it down", tone: 'b' as const }],
      [15.3, { log: 'you, to n5: turn new_checkout off', tone: 'plain' as const }],
      [19.5, { log: 'n5: ok. 3 of us have written it down', tone: 'a' as const }],
    ]),
    say: at(t, [
      [0, 'Same five servers, same break in the same place. But now they keep diaries.'],
      [4, 'The three elect n5. n1 still thinks it is the leader, and nothing can stop it thinking that.'],
      [7.5, 'You ask n1. It writes the change down in pencil and passes it on.'],
      [10.5, 'One "got it" comes back. That makes two, and two is not three. It waits.'],
      [12.3, "So it doesn't say ok. That's the whole fix."],
      [15.3, 'You try the other side. n5 writes it down, and two others write it down.'],
      [19.5, "Three. Now it's in ink, and now you get your ok."],
      [21.8, "The network is fixed. n1's pencil line gets rubbed out, and nobody cares, because nobody was promised it."],
    ]),
  }
}

function reboot(t: number): Frame {
  const node = (id: number): Node => {
    if (id === 1) return t < 4.5
      ? { role: 'leader', tag: 'leader, term 1', diary: [on0, off(1, true)], lit: false }
      : { role: 'dead', tag: 'dead', diary: [on0, off(1, true)], lit: false }
    if (id <= 3) {
      const wiped = t >= (id === 2 ? 19 : 19.6)
      return { role: 'follower', tag: t < 8.6 ? 'term 1' : 'term 2', diary: wiped ? [on0] : [on0, off(1, true)], lit: wiped && t < 21 }
    }
    if (t < 4.5) return { role: 'dead', tag: 'rebooting', diary: [on0], lit: false }
    if (id === 4) return t < 7 ? { role: 'follower', tag: 'term 1', diary: [on0], lit: false }
      : t < 14 ? { role: 'asking', tag: 'vote for me', diary: [on0], lit: false }
      : { role: 'leader', tag: 'leader, term 2', diary: [on0], lit: false }
    return { role: 'follower', tag: t < 8.6 ? 'term 1' : 'term 2', diary: [on0], lit: false }
  }
  return {
    nodes: five(node),
    msgs: flying(t, [
      [7.3, 8.9, 4, 2, 'vote?', 'plain'], [7.3, 8.9, 4, 3, 'vote?', 'plain'], [7.3, 8.9, 4, 5, 'vote?', 'plain'],
      [11, 12.6, 5, 4, 'yes', 'a'], [11.4, 13.3, 2, 4, 'yes', 'a'], [11.8, 14, 3, 4, 'yes', 'a'],
      [17, 19, 4, 2, 'on', 'b'], [17, 19.6, 4, 3, 'on', 'b'], [17, 18.8, 4, 5, 'on', 'b'],
    ]),
    cut: false,
    ...at(t, [
      [0, { log: 'n1: ok. 3 of us have written it down', tone: 'a' as const }],
      [21, { log: 'is new_checkout on?  yes.', tone: 'b' as const }],
    ]),
    say: at(t, [
      [0, 'The flag is off, properly. Three diaries say so. n4 and n5 were rebooting and missed it.'],
      [4.5, 'n1 dies, just as n4 and n5 come back.'],
      [7, "n4 runs out of patience first, and asks for votes. It has never heard of your change."],
      [11, "Everybody says yes. Why wouldn't they? We never told them to check."],
      [14.5, 'So n4 is the leader. And what do followers do with a leader’s diary?'],
      [17, 'They copy it.'],
      [20.8, 'n2 and n3 had the change, in ink. They just rubbed it out themselves.'],
    ]),
  }
}

function refused(t: number): Frame {
  const node = (id: number): Node => {
    if (id === 1) return t < 4.5
      ? { role: 'leader', tag: 'leader, term 1', diary: [on0, off(1, true)], lit: false }
      : { role: 'dead', tag: 'dead', diary: [on0, off(1, true)], lit: false }
    if (id === 2) return { role: 'follower', tag: t < 8.6 ? 'term 1' : t < 17.6 ? 'term 2' : 'term 3', diary: [on0, off(1, true)], lit: t >= 9 && t < 11.5 }
    if (id === 3) return t < 16 ? { role: 'follower', tag: t < 8.6 ? 'term 1' : 'term 2', diary: [on0, off(1, true)], lit: t >= 9 && t < 11.5 }
      : t < 19.5 ? { role: 'asking', tag: 'vote for me', diary: [on0, off(1, true)], lit: false }
      : { role: 'leader', tag: 'leader, term 3', diary: [on0, off(1, true)], lit: false }
    if (t < 4.5) return { role: 'dead', tag: 'rebooting', diary: [on0], lit: false }
    const d = t >= (id === 4 ? 23.6 : 24) ? [on0, off(1, true)] : [on0]
    if (id === 4) return t < 7 ? { role: 'follower', tag: 'term 1', diary: d, lit: false }
      : t < 16.5 ? { role: 'asking', tag: t < 13 ? 'vote for me' : '2 votes', diary: d, lit: false }
      : { role: 'follower', tag: 'term 3', diary: d, lit: false }
    return { role: 'follower', tag: t < 8.6 ? 'term 1' : t < 17.6 ? 'term 2' : 'term 3', diary: d, lit: false }
  }
  return {
    nodes: five(node),
    msgs: flying(t, [
      [7.3, 8.9, 4, 2, 'vote?', 'plain'], [7.3, 8.9, 4, 3, 'vote?', 'plain'], [7.3, 8.9, 4, 5, 'vote?', 'plain'],
      [10.5, 12.3, 5, 4, 'yes', 'a'], [10.5, 12.5, 2, 4, 'no', 'b'], [10.5, 12.7, 3, 4, 'no', 'b'],
      [16.2, 17.6, 3, 2, 'vote?', 'plain'], [16.2, 17.6, 3, 4, 'vote?', 'plain'], [16.2, 17.6, 3, 5, 'vote?', 'plain'],
      [17.8, 19.3, 2, 3, 'yes', 'a'], [17.8, 19.3, 4, 3, 'yes', 'a'], [17.8, 19.3, 5, 3, 'yes', 'a'],
      [22, 23.6, 3, 4, 'on, off', 'a'], [22, 24, 3, 5, 'on, off', 'a'],
    ]),
    cut: false,
    ...at(t, [
      [0, { log: 'n1: ok. 3 of us have written it down', tone: 'a' as const }],
      [10.5, { log: "n2: no, n4. you're missing things I know", tone: 'b' as const }],
      [24.3, { log: 'is new_checkout on?  no.', tone: 'a' as const }],
    ]),
    say: at(t, [
      [0, 'The same morning, down to the millisecond. One rule is different.'],
      [4.5, 'n1 dies, n4 and n5 come back.'],
      [7, 'n4 runs out of patience first again, and asks. But now the request says what is in its diary.'],
      [10.5, "n5's diary is no better, so n5 says yes. n2 and n3 know something n4 doesn't. They say no."],
      [13.2, "That's two votes. n4 can't win."],
      [16, 'n3 tries next. There is nobody who can say its diary is missing anything.'],
      [19.5, 'n3 is the leader, and the diary everybody copies is one with your change in it.'],
      [24, "n1 is still dead. Your flag is still off."],
    ]),
  }
}

export const scenes: Record<Kind, { end: number; frame: (t: number) => Frame; alt: string }> = {
  crossing: { end: 25, frame: crossing, alt: 'An animation. One server is told to turn a feature flag off and another is told to turn it on. Both tell the other four. The messages arrive in different orders, and the servers end up as on, on, on, off, off.' },
  trust: { end: 29, frame: trust, alt: 'An animation. The network splits five servers into two and three. The three elect a new leader, but the old leader still thinks it leads, accepts a request to turn the flag off and says ok. When the network is fixed it copies the new leader, and the flag is on again on every server.' },
  diary: { end: 29, frame: diary, alt: 'An animation. In the same network split, the old leader can only get two servers to write the change down, so it refuses to say ok. The new leader gets three, and says ok. When the network is fixed, the unconfirmed line is replaced and the flag is off on every server.' },
  reboot: { end: 26, frame: reboot, alt: 'An animation. Three servers have saved the flag as off. The leader dies and a server that missed the change wins the election. The others copy its diary, which erases the saved change, and the flag is on again.' },
  refused: { end: 29, frame: refused, alt: 'An animation. The same election, but servers refuse to vote for a candidate whose diary is missing things they know. The first candidate gets only two votes. A server that has the change wins, and the flag stays off.' },
}
