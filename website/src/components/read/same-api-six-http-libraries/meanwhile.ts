// Two people ask the same server for two books, on net/http and on Fiber, side by side.
// A frame is a function of the clock. The order of events is the order in the ./meanwhile run.
export const END = 28
const ADA = 2, BOB = 7, PANIC = 12, AFTER = 16.5, DONE = 21.5

type State = 'off' | 'busy' | 'ok' | 'bad'
type Person = { state: State; text: string; p: number }
type Server = { dead: boolean; status: string; ada: Person; bob: Person }
export type Frame = { servers: [Server, Server]; say: string }

export const alt = 'The same two requests, sent to a net/http server and a Fiber server. On both, Ada asks for Ulysses, which takes a while, and then Bob asks for the Necronomicon, which makes the handler panic. On net/http only Bob’s connection is closed, and Ada gets Ulysses. On Fiber the panic ends the whole program, so Ada’s request is dropped too.'

export function frame(t: number): Frame {
  const server = (fiber: boolean): Server => {
    const dead = fiber && t >= AFTER
    const p = Math.min(1, Math.max(0, (Math.min(t, fiber ? AFTER : DONE) - ADA) / (DONE - ADA)))
    let ada: Person = { state: 'off', text: 'hasn’t asked yet', p: 0 }
    if (t >= ADA) ada = { state: 'busy', text: 'fetching Ulysses…', p }
    if (dead) ada = { state: 'bad', text: 'empty reply from server', p }
    else if (!fiber && t >= DONE) ada = { state: 'ok', text: '200, here’s Ulysses', p: 1 }
    let bob: Person = { state: 'off', text: 'hasn’t asked yet', p: 0 }
    if (t >= BOB) bob = { state: 'busy', text: 'fetching Necronomicon…', p: 0 }
    if (t >= PANIC) bob = { state: 'bad', text: 'panic: nil pointer', p: 0 }
    if (t >= AFTER) bob = { state: 'bad', text: 'empty reply from server', p: 0 }
    return { dead, status: dead ? 'program exited' : 'running', ada, bob }
  }
  let say = 'Same code, same bug, two different servers.'
  if (t >= ADA) say = 'Ada asks each of them for Ulysses. It’s a long book, so this takes a while.'
  if (t >= BOB) say = 'While Ada waits, Bob asks the same server for the Necronomicon.'
  if (t >= PANIC) say = 'Bob’s request hits the nil pointer. Both handlers panic.'
  if (t >= AFTER) say = 'net/http catches it and hangs up on Bob. In Fiber nobody catches it, so the program ends.'
  if (t >= DONE) say = 'On net/http, Ada gets a book. On Fiber, Ada gets nothing, and neither will anyone else.'
  return { servers: [server(false), server(true)], say }
}
