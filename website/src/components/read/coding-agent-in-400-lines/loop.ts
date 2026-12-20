// The loop: three requests, each one the whole conversation again. A pure function of seconds.
// The message counts and byte sizes are from the `loop` session of guides/gohelp-2-agent (seen/log.txt).
export type Who = 'you' | 'model' | 'us'
export const messages: { who: Who; text: string }[] = [
  { who: 'you', text: 'why is my test failing?' },
  { who: 'model', text: 'read_file comments_test.go, please' },
  { who: 'us', text: 'here it is: package blog …' },
  { who: 'model', text: 'read_file comments.go, please' },
  { who: 'us', text: 'here it is: package blog …' },
  { who: 'model', text: 'your test wants "1 comment" …' },
]
export const end = 36

type Frame = {
  have: number // how many messages our program is holding
  room: number // how many of them are in front of the model right now
  reply: number // index of the reply the model has just written, or -1
  disk: boolean // our code is reading a file
  head: string
  say: string
}

const trips = [
  { at: 3, n: 1, bytes: '2,575 bytes' },
  { at: 13, n: 3, bytes: '3,241 bytes' },
  { at: 23, n: 5, bytes: '3,692 bytes' },
]
const says: [number, string][] = [
  [0, 'Our program keeps the conversation. So far it is one question.'],
  [3, 'Request 1. We send the conversation, all one message of it.'],
  [6, 'The model writes a reply: it would like to see the test file.'],
  [9, 'We read the file, on our disk, with our code. The result goes on the pile.'],
  [13, 'Request 2. The model remembers nothing, so it gets all three messages.'],
  [16, 'Now it would like to see comments.go.'],
  [19, 'We read that one too.'],
  [23, 'Request 3. All five messages, from the top, to a model that has never seen any of them.'],
  [27.5, "This reply doesn't ask for anything, so the loop ends."],
  [31.5, 'Three requests. The question was sent three times, and the test file twice.'],
]

export function frame(t: number): Frame {
  // when each message lands on our pile
  const lands = [0, 7.6, 10.2, 17.3, 20.2, 28.3]
  const have = lands.filter(x => x <= t).length
  let room = 0, reply = -1, head = 'empty'
  trips.forEach((trip, i) => {
    const gone = i < 2 ? trip.at + 6 : Infinity
    if (t >= trip.at && t < gone) {
      room = Math.min(trip.n, 1 + Math.floor((t - trip.at) / 0.3))
      head = `request ${i + 1} · ${trip.n} ${trip.n === 1 ? 'message' : 'messages'} · ${trip.bytes}`
      if (t >= trip.at + (i < 2 ? 3 : 4)) reply = trip.n
    }
  })
  return {
    have, room, reply, head,
    disk: (t >= 9 && t < 12.3) || (t >= 19 && t < 22.3),
    say: says.findLast(s => s[0] <= t)![1],
  }
}
