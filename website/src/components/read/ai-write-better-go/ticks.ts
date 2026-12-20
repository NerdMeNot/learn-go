// The same to-do item, marked done twice: once by the diff at the top of the article (the tick
// lands on a copy of a copy) and once by the code the assistant wrote (it lands on the list).
// A frame is a pure function of seconds.
export type Kind = 'copies' | 'fixed'
type Card = { show: boolean; tone: 'plain' | 'good' | 'bad' | 'gone'; text: string; note: string }
type Frame = { say: string; line: number; cards: [Card, Card, Card] }

const off = '[ ] write the parser'
const on = '[x] write the parser'
const card = (text: string, tone: Card['tone'] = 'plain', note = ''): Card => ({ show: true, tone, text, note })
const none: Card = { show: false, tone: 'plain', text: off, note: '' }

type Scene = { end: number; alt: string; code: string[]; labels: [string, string, string]; steps: (Frame & { at: number })[] }

export const scenes: Record<Kind, Scene> = {
  copies: {
    end: 32,
    alt: 'An unticked to-do item in the list. The range loop makes a copy of it called t. Calling MarkDone, which has a value receiver, copies it a second time. MarkDone ticks the box on that second copy. When MarkDone returns, the second copy is thrown away, then the loop moves on and throws away the first. The item in the list was never ticked.',
    code: ['for _, t := range todos {', '    t.MarkDone()', '}', '', 'func (t Todo) MarkDone() {', '    t.Done = true', '}'],
    labels: ['in your list', 'the loop’s copy', 'MarkDone’s copy'],
    steps: [
      { at: 0, line: -1, say: 'Here’s the first item on your list. Not done yet.', cards: [card(off), none, none] },
      { at: 5, line: 0, say: 'range doesn’t hand you the item. It hands you a copy of it, called t.', cards: [card(off), card(off), none] },
      { at: 11, line: 4, say: 'Then you call MarkDone, and a value receiver copies it again.', cards: [card(off), card(off), card(off)] },
      { at: 17, line: 5, say: 'Now tick the box. On the copy of the copy.', cards: [card(off), card(off), card(on, 'good', 'ticked!')] },
      { at: 22, line: 6, say: 'MarkDone returns, and its copy goes in the bin. Tick and all.', cards: [card(off), card(off), card(on, 'gone', 'thrown away')] },
      { at: 27, line: -1, say: 'The loop moves on and bins the other one. Your list never heard about any of it.', cards: [card(off, 'bad', 'still not done'), card(off, 'gone', 'thrown away'), card(on, 'gone', 'thrown away')] },
    ],
  },
  fixed: {
    end: 27,
    alt: 'The same unticked to-do item. This time the loop goes by index, so it gets a position and copies nothing. MarkDone has a pointer receiver, so it gets the address of the item and copies nothing either. It ticks the box on the item in the list, and after it returns the tick is still there.',
    code: ['for i := range todos {', '    todos[i].MarkDone()', '}', '', 'func (t *Todo) MarkDone() {', '    t.Done = true', '}'],
    labels: ['in your list', 'what the loop has', 'what MarkDone has'],
    steps: [
      { at: 0, line: -1, say: 'Same list, same item.', cards: [card(off), none, none] },
      { at: 4, line: 0, say: 'This loop hands you a position. i is 0, and nothing has been copied.', cards: [card(off), card('i = 0', 'plain', 'just a number'), none] },
      { at: 10, line: 4, say: 'The pointer receiver gets the address of that item. Still nothing copied.', cards: [card(off), card('i = 0', 'plain', 'just a number'), card('t → todos[0]', 'plain', 'just an address')] },
      { at: 16, line: 5, say: 'So when it ticks the box, it’s your box.', cards: [card(on, 'good', 'ticked!'), card('i = 0', 'plain', 'just a number'), card('t → todos[0]', 'plain', 'just an address')] },
      { at: 21, line: -1, say: 'MarkDone returns, the loop moves on, and the tick is still there.', cards: [card(on, 'good', 'done'), none, none] },
    ],
  },
}

export function frame(kind: Kind, t: number): Frame {
  const { steps } = scenes[kind]
  return steps.findLast(s => s.at <= t) ?? steps[0]
}
