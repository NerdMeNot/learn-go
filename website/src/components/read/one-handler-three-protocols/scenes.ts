// The same response, id 42, arriving at a browser: once as gRPC and once as gRPC-Web.
// A frame is a pure function of seconds.
export type SceneName = 'grpc' | 'web'

type Part = { label: string; text: string; from: number; to: number }
type Scene = {
  end: number
  label: string
  parts: Part[]
  says: [number, string][]
  stops: boolean // the last part gets as far as the browser and no further
  verdict: [string, string]
}

export const scenes: Record<SceneName, Scene> = {
  grpc: {
    end: 25,
    label: 'A gRPC response arrives at a browser in three parts. The headers, 200, are passed on to the fetch call. The body, containing Ada, is passed on too. The last part, trailers saying grpc-status 0, reaches the browser and is not passed on, so the JavaScript has Ada but no way to know whether the call worked.',
    stops: true,
    parts: [
      { label: 'headers', text: '200', from: 3, to: 6 },
      { label: 'body', text: 'Ada', from: 7.5, to: 10.5 },
      { label: 'trailers', text: 'grpc-status: 0', from: 12.5, to: 15 },
    ],
    says: [
      [0, 'The answer for user 42 comes in three parts.'],
      [3, 'First the headers. The browser passes those to your code.'],
      [7.5, 'Then the body, with Ada in it. That goes through too.'],
      [12.5, 'Last comes the verdict: it worked. It comes as trailers.'],
      [16.5, 'And a browser does not give trailers to JavaScript.'],
      [20, 'So you have Ada, and no idea whether the call worked.'],
    ],
    verdict: ['did it work?', 'no idea'],
  },
  web: {
    end: 24,
    label: 'The same response as gRPC-Web. The headers and the body with Ada are passed on as before. The verdict, grpc-status 0, is now one more piece of body with the byte 80 in front, so the browser passes it on as well and the JavaScript knows the call worked.',
    stops: false,
    parts: [
      { label: 'headers', text: '200', from: 3, to: 6 },
      { label: 'body', text: 'Ada', from: 7.5, to: 10.5 },
      { label: 'more body', text: '80 grpc-status: 0', from: 12.5, to: 17.5 },
    ],
    says: [
      [0, 'Same question, same answer, this time in gRPC-Web.'],
      [3, 'Headers. Through they go.'],
      [7.5, 'Ada. Through as well.'],
      [12.5, 'The verdict is now just more body, with an 80 on the front.'],
      [19, 'You have Ada, and you know it worked.'],
    ],
    verdict: ['did it work?', 'yes'],
  },
}

const ease = (x: number) => (x < 0.5 ? 2 * x * x : 1 - (-2 * x + 2) ** 2 / 2)
const clamp = (x: number) => Math.min(1, Math.max(0, x))

export function frame(name: SceneName, t: number) {
  const s = scenes[name]
  const parts = s.parts.map((p, i) => {
    const last = i === s.parts.length - 1
    const k = ease(clamp((t - p.from) / (p.to - p.from)))
    const stops = s.stops && last
    return {
      x: stops ? k * 0.5 : k,
      state: stops
        ? t >= 16.5 ? 'kept' : 'going'
        : k >= 1 ? 'got' : 'going',
    }
  })
  let say = s.says[0][1]
  for (const [at, text] of s.says) if (t >= at) say = text
  const known = t >= s.says[s.says.length - 1][0]
  return { parts, say, known }
}
