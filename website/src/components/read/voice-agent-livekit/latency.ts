// The same question put to two agents, with the clock running at half speed. The stage times are
// from the `naive` and `stream` runs (gohelp call -agent naive ask, gohelp call -agent stream ask), measured from the
// moment the caller stopped talking. The delays of speech to text, the model and text to speech
// are the stand-ins' configured delays, not measurements of real services.
export const span = 8
export const lanes = [
  { name: 'The naive agent', note: 'finishes each stage before starting the next', stages: [0.79, 0.7, 1.79, 2.25], first: 5.55 },
  { name: 'The streaming agent', note: 'passes on each piece as soon as there is one', stages: [0.79, 0.15, 0.99, 0.25], first: 2.18 },
]
export const stageNames = ['making sure you’d finished', 'speech to text', 'gohelp and the model', 'text to speech']
const lead = 1.5
const slow = 2
export const end = 22

const says: [number, string][] = [
  [0, 'Same question, same moment. Both agents start by waiting to be sure you’ve finished.'],
  [2.18, 'The streaming agent starts talking. The naive one is still waiting for its model.'],
  [3.3, 'The naive agent has the whole reply written. Only now does it ask the voice to say it.'],
  [5.55, 'At last. Its first word comes 5.55 s after you stopped. The other agent started more than 3 s ago.'],
]

export function frame(t: number) {
  const r = Math.min(span, Math.max(0, (t - lead) / slow))
  return {
    r,
    lanes: lanes.map(l => ({ silence: Math.min(r, l.first), talking: r >= l.first })),
    say: says.findLast(s => s[0] <= r)![1],
  }
}
