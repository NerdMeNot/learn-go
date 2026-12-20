// What Trip shows at a given second. Two scenes with the same parts: a handler that says hello
// and naps for 5 seconds, without a Flush and with one. The clock is the request's own clock:
// it only moves while the handler is asleep, because everything else takes no time at all.
export type SceneName = 'wait' | 'flush'

type Beat = {
  from: number
  line: number // which line of the handler is running; -1 before and after
  bag: string[] // what is sitting in net/http's buffer
  wire: 'idle' | 'sending'
  curl: [string, string][] // [when, what]
  say: string
}

const hello: [string, string] = ['0s', '$ curl -i localhost:8080']

export const scenes: Record<SceneName, {
  end: number
  code: string[]
  nap: [number, number] // the seconds of animation during which the 5s nap happens
  beats: Beat[]
  label: string
}> = {
  wait: {
    end: 30,
    code: ['fmt.Fprintln(w, "hello")', 'time.Sleep(5 * time.Second)', '} // return'],
    nap: [8.5, 16.5],
    label: "An animation. A handler writes hello, and the word goes into net/http's buffer inside the server. The handler then sleeps for five seconds while hello sits in the buffer and curl receives nothing. When the handler returns, Go counts the six bytes, adds Content-Length: 6 above hello, and sends both. hello appears in curl after five seconds.",
    beats: [
      { from: 0, line: -1, bag: [], wire: 'idle', curl: [hello], say: 'A request comes in, and net/http calls your handler.' },
      { from: 4, line: 0, bag: ['hello'], wire: 'idle', curl: [hello], say: "You write hello. It goes into a buffer, in your server's memory." },
      { from: 8.5, line: 1, bag: ['hello'], wire: 'idle', curl: [hello], say: "Now you nap. hello is sitting right there, and curl hasn't been sent a thing." },
      { from: 16.5, line: 2, bag: ['Content-Length: 6', 'hello'], wire: 'idle', curl: [hello], say: 'You return. Only now can Go count what you wrote, and put the number on top.' },
      { from: 21.5, line: 2, bag: [], wire: 'sending', curl: [hello], say: 'And then it sends the lot.' },
      { from: 23.5, line: -1, bag: [], wire: 'idle', curl: [hello, ['5s', 'Content-Length: 6'], ['5s', 'hello']], say: 'hello was written straight away. It reached curl five seconds later.' },
    ],
  },
  flush: {
    end: 32,
    code: ['fmt.Fprintln(w, "hello")', 'Flush()', 'time.Sleep(5 * time.Second)', '} // return'],
    nap: [13, 21],
    label: "An animation. A handler writes hello into net/http's buffer and then calls Flush. Go cannot count a length yet, so it puts Transfer-Encoding: chunked on top and sends hello immediately. hello appears in curl at zero seconds. The handler then sleeps for five seconds, and when it returns Go sends a final empty chunk that tells curl that's all.",
    beats: [
      { from: 0, line: -1, bag: [], wire: 'idle', curl: [hello], say: 'Same request, same handler, one extra line.' },
      { from: 3.5, line: 0, bag: ['hello'], wire: 'idle', curl: [hello], say: 'You write hello. Into the buffer it goes, same as before.' },
      { from: 7, line: 1, bag: ['Transfer-Encoding: chunked', 'hello'], wire: 'sending', curl: [hello], say: "Flush means send it now. Go can't count yet, so the header says: coming in pieces." },
      { from: 10.5, line: 1, bag: [], wire: 'idle', curl: [hello, ['0s', 'Transfer-Encoding: chunked'], ['0s', 'hello']], say: "And hello is on curl's screen." },
      { from: 13, line: 2, bag: [], wire: 'idle', curl: [hello, ['0s', 'Transfer-Encoding: chunked'], ['0s', 'hello']], say: "Now nap as long as you like. There's nothing left in the buffer to sit on." },
      { from: 21, line: 3, bag: ['a piece of length 0'], wire: 'sending', curl: [hello, ['0s', 'Transfer-Encoding: chunked'], ['0s', 'hello']], say: "You return, and Go sends one last piece with nothing in it. That means that's all." },
      { from: 25.5, line: -1, bag: [], wire: 'idle', curl: [hello, ['0s', 'Transfer-Encoding: chunked'], ['0s', 'hello'], ['5s', '(curl is finished)']], say: 'Same five-second nap. This time nobody had to wait for hello.' },
    ],
  },
}

export function frame(name: SceneName, t: number) {
  const s = scenes[name]
  const b = s.beats.findLast(b => b.from <= t) ?? s.beats[0]
  const nap = Math.max(0, Math.min(1, (t - s.nap[0]) / (s.nap[1] - s.nap[0])))
  return { ...b, nap, clock: `${Math.floor(nap * 5 + 1e-6)}s`, napping: t >= s.nap[0] && t < s.nap[1] }
}
