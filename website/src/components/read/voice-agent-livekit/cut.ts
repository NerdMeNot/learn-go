// The same interruption twice. The 8.00 s and the 0.00 s are from the `cancel` and `barge` runs
// (gohelp call -agent cancel interrupt, gohelp call -agent barge interrupt): the time between you speaking and the
// last sound reaching you. How fast the queue fills is drawn, not measured.
export const cutAt = 3 // you spoke 3 s after the agent began
export const total = 11.9 // seconds of audio that had been made by then
export const cells = 12
export const lanes = [
  { name: 'The first agent', note: 'cancels the model and the voice', playsUntil: cutAt + 8.00, listens: false },
  { name: 'The second agent', note: 'cancels those, and tells the speaker too', playsUntil: cutAt + 0, listens: true },
]
const lead = 1.5
const pace = 0.6 // real seconds per second drawn
export const end = 26

const says: [number, string][] = [
  [0, 'The voice makes audio faster than anyone can listen to it, so the queue fills up and the speaker works through it.'],
  [cutAt, 'You say “no wait, what is a channel?” and both agents cancel their context.'],
  [4.4, 'The model and the voice stop. Only the second agent told its speaker.'],
  [7, 'The first agent is still reading out the queue.'],
  [11.2, 'Eight seconds after you spoke, it finally goes quiet. The other one took no time at all.'],
]

export function frame(t: number) {
  const u = Math.min(12, Math.max(0, (t - lead) * pace))
  const produced = Math.min(total, (total / cutAt) * u)
  return {
    u,
    produced,
    cut: u >= cutAt,
    lanes: lanes.map(l => {
      const played = Math.min(u, l.playsUntil)
      const talking = u < l.playsUntil
      // an agent that tells its speaker throws the queue away
      const queued = !talking && l.listens ? played : produced
      return { played, queued, talking, after: Math.max(0, played - cutAt) }
    }),
    say: says.findLast(s => s[0] <= u)![1],
  }
}
