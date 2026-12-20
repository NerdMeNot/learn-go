// An event that commits behind a reader's bookmark. A pure function from seconds to the screen.
type Row = 'none' | 'pencil' | 'ink' | 'lost'
export type Frame = {
  rows: { state: Row; text: string }[]
  mark: number
  reader: { state: 'idle' | 'busy' | 'bad'; text: string }
  say: string
}

const at = <T>(t: number, steps: [number, T][]) => steps.findLast(s => s[0] <= t)![1]

export function frame(t: number): Frame {
  return {
    rows: [
      at(t, [
        [0, { state: 'none' as Row, text: 'nothing yet' }],
        [4, { state: 'pencil' as Row, text: 'ada (not committed)' }],
        [19.5, { state: 'lost' as Row, text: 'ada' }],
      ]),
      at(t, [
        [0, { state: 'none' as Row, text: 'nothing yet' }],
        [9, { state: 'ink' as Row, text: 'grace' }],
      ]),
    ],
    mark: t < 14.5 ? 0 : 2,
    reader: at(t, [
      [0, { state: 'idle' as const, text: 'seen: nobody' }],
      [14.5, { state: 'busy' as const, text: 'anything after 0? yes: grace' }],
      [19.5, { state: 'idle' as const, text: 'seen: grace' }],
      [24.5, { state: 'bad' as const, text: 'anything after 2? nope' }],
    ]),
    say: at(t, [
      [0, 'Analytics keeps a bookmark: the number of the last event it has read. Right now that’s 0.'],
      [4, 'Ada signs up and is handed number 1. Ada’s transaction is still open, so nobody else can see the row.'],
      [9, 'Grace signs up a moment later, is handed number 2, and commits straight away.'],
      [14.5, 'Analytics asks for anything after 0. It can see Grace and only Grace, so it moves its bookmark to 2.'],
      [19.5, 'Now Ada commits. Event 1 appears, behind the bookmark.'],
      [24.5, 'From now on analytics only ever asks about what comes after 2. Ada will never be counted.'],
    ]),
  }
}

export const end = 31
export const alt = 'An animation of an events table and a reader with a bookmark. Ada’s signup takes id 1 but has not committed. Grace’s signup takes id 2 and commits. The reader asks for events after 0, sees only Grace, and moves its bookmark to 2. Then Ada’s event 1 commits, behind the bookmark, and when the reader asks for events after 2 it gets nothing.'
