// Three listeners, one call. The call is the one from the `patience` run: "Is a channel", a 0.3s
// breath, "safe to close", a 0.9s pause, "twice?". Real seconds are slowed to a quarter. A pure
// function of seconds.
export const span = 4.4 // seconds of call drawn
export const blocks = [
  { from: 0, to: 0.59, text: 'Is a channel' },
  { from: 0.89, to: 1.83, text: 'safe to close' },
  { from: 2.73, to: 3.17, text: 'twice?' },
]
export const waits = [0.2, 0.5, 1.2]
const lead = 1.5
const slow = 4
export const end = 22

type Row = { bar: { from: number; len: number; full: boolean } | null; heard: string[] }

// What one listener has decided by real time r: the bar is how long it has been counting quiet,
// and a group of blocks becomes one question once the quiet after it lasts as long as it waits.
function listener(wait: number, r: number): Row {
  const heard: string[] = []
  let group: string[] = []
  let bar: Row['bar'] = null
  blocks.forEach((b, i) => {
    group.push(b.text)
    const next = blocks[i + 1]
    if (r >= b.to && (!next || r < next.from)) bar = { from: b.to, len: Math.min(wait, r - b.to), full: r >= b.to + wait }
    if (!next || next.from - b.to > wait) {
      if (r >= b.to + wait) heard.push(group.join(' '))
      group = []
    }
  })
  return { bar, heard }
}

const says: [number, string][] = [
  [0, 'Three listeners hear the same call. They differ only in how long they wait.'],
  [0.59, "A breath after “Is a channel”. The 0.2 s listener decides you've finished."],
  [1.83, 'Then you stop to think. The 0.2 s listener cuts in again, and the 0.5 s one gives up too.'],
  [2.73, '“twice?” Only the patient listener has been waiting all along.'],
  [3.17, 'The others decide you’ve finished, again. The patient one is still counting.'],
  [4.37, 'Three questions, two questions, one question. The same call, heard three ways.'],
]

export function frame(t: number) {
  const r = Math.min(span, Math.max(0, (t - lead) / slow))
  return {
    r,
    rows: waits.map(w => listener(w, r)),
    say: says.findLast(s => s[0] <= r)![1],
  }
}
