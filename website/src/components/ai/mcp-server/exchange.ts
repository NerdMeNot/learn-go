// The whole life of one tool call, as a list of messages that appear one after another.
// A pure function of the clock: frame(t) says which cards are showing and which one is lit.
// The JSON methods and the text are from the real runs of gohelp and godoc-mcp on this
// page; the model's part (a script, fakeclaude) and gohelp's inner workings are drawn, and marked as drawn.

export type Who = 'host' | 'server' | 'note'
export interface Card { who: Who; method?: string; text: string; drawn?: boolean }

export const cards: Card[] = [
  { who: 'note', text: 'gohelp starts your binary, godoc-mcp -root testdata, and keeps hold of its stdin and stdout.' },
  { who: 'host', method: 'initialize', text: 'Hello. I speak 2025-11-25. (Then a notification, no reply: I am ready.)' },
  { who: 'server', text: 'Same here. I have tools.' },
  { who: 'host', method: 'tools/list', text: 'Show me the tools.' },
  { who: 'server', method: 'go_doc', text: 'Its description and its input schema (the JSON you read above).' },
  { who: 'note', text: 'gohelp puts those words in front of the model as mcp__godoc__go_doc. Drawn: a script played the model.', drawn: true },
  { who: 'host', method: 'tools/call', text: 'go_doc {"symbol": "strings.Builder.WriteString"}, as the script chose.', drawn: true },
  { who: 'note', text: 'godoc-mcp runs  go doc -- strings.Builder.WriteString  and reads what it prints.' },
  { who: 'server', text: 'package strings ... func (b *Builder) WriteString(s string) (int, error)' },
  { who: 'note', text: 'gohelp hands that text back to the model as a tool result. Drawn.', drawn: true },
]

// When each card appears, in seconds.
const at = [0.6, 3.2, 5.2, 7.4, 9.4, 12, 14.4, 17, 19, 21.4]
export const end = 26

const says: [number, string][] = [
  [0, 'First gohelp starts your program. Nothing is sent yet.'],
  [3.2, 'It says hello. One line of JSON on stdin.'],
  [7.4, 'Then it asks for your tools, and your descriptions go to the model.'],
  [14.4, 'The model picks the tool and fills in the arguments. This part is drawn.'],
  [17, 'Your server does the work. Everything else was bookkeeping.'],
  [21.4, 'The text goes back to the model, which can finally stop guessing.'],
]

export function frame(t: number) {
  const shown = at.filter(a => t >= a).length
  const say = [...says].reverse().find(([s]) => t >= s)![1]
  return { shown, lit: shown - 1, say }
}

export const alt = 'One tool call, start to finish. gohelp starts the server, says hello with initialize, asks for its tools, the scripted model picks go_doc with the symbol strings.Builder.WriteString, the server runs go doc and returns the text, and gohelp hands it back to the model. The messages are from real runs; the model and gohelp\'s inner workings are drawn.'
