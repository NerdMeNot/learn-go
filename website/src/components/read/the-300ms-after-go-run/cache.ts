// The build cache, told as four runs of the same command. A frame is a pure function of seconds.
// The fingerprints are the real first six characters of `sha256sum main.go` in the runs on the page.
export const end = 31

export const prints = { hello: '271e33', jello: '7b3aa5', howdy: '991d6d' }
type File = keyof typeof prints

export const alt = 'A drawing of the build cache over four runs of go run main.go. First, the file says hello, its fingerprint 271e33 is already in the cache, so Go runs the saved program without compiling anything. Second, the file says jello, its fingerprint 7b3aa5 is new, so Go compiles, links, saves a new program and runs it. Third, the edit is undone, the fingerprint is 271e33 again, and Go runs the program it saved before. Fourth, only the comment changes, the fingerprint becomes 991d6d, which is new, so Go compiles and links again.'

type State = 'off' | 'now' | 'done' | 'skip'
export type Frame = {
  word: string, comment: string, changed: '' | 'word' | 'comment'
  print: string
  lookup: '' | 'hit' | 'miss'
  steps: [State, State, State] // compile, link, run
  shelf: { print: string, shown: boolean, lit: boolean }[]
  says: string // what the terminal printed, once it has
  say: string
}

// `look` and `act` are seconds into the run: when the answer from the cache shows, and when Go acts on it.
type Run = { file: File, word: string, comment: string, changed: Frame['changed'], hit: boolean, start: number, look: number, act: number, lines: [string, string, string] }
const runs: Run[] = [
  { file: 'hello', word: 'hello', comment: 'say hello', changed: '', hit: true, start: 0, look: 2.6, act: 2.6,
    lines: ['Go takes a fingerprint of the file.', '', 'That label is in the cache already, so it just runs that program.'] },
  { file: 'jello', word: 'jello', comment: 'say hello', changed: 'word', hit: false, start: 6.5, look: 2.8, act: 5.3,
    lines: ['Change one letter and the fingerprint is completely different.', 'Nothing in the cache has that label.', 'So: compile, link, keep a copy, run.'] },
  { file: 'hello', word: 'hello', comment: 'say hello', changed: 'word', hit: true, start: 16, look: 3, act: 3,
    lines: ['Now undo it. Same bytes as before, so the same fingerprint.', '', 'It has been here before. No compiling.'] },
  { file: 'howdy', word: 'hello', comment: 'say howdy', changed: 'comment', hit: false, start: 22, look: 2.5, act: 5,
    lines: ['Now change nothing but the comment.', 'A comment is bytes too. New fingerprint.', 'Compile and link again, for a program that does the same thing.'] },
]

export function frame(t: number): Frame {
  let i = runs.length - 1
  while (i > 0 && t < runs[i].start) i--
  const r = runs[i]
  const u = t - r.start
  // Beats inside one run: fingerprint, look it up, then act on the answer.
  const { look, act } = r
  const miss = !r.hit
  const steps: Frame['steps'] = ['off', 'off', 'off']
  let ran = false
  if (u >= act) {
    if (miss) {
      steps[0] = u < act + 1.2 ? 'now' : 'done'
      steps[1] = u < act + 1.2 ? 'off' : u < act + 2.4 ? 'now' : 'done'
      steps[2] = u < act + 2.4 ? 'off' : u < act + 3.3 ? 'now' : 'done'
      ran = u >= act + 2.9
    } else {
      steps[0] = steps[1] = 'skip'
      steps[2] = u < act + 1 ? 'now' : 'done'
      ran = u >= act + 0.6
    }
  }
  const stored = (p: File) => {
    if (p === 'hello') return true
    const by = runs.find(x => x.file === p)!
    return t >= by.start + act + 2.4
  }
  return {
    word: r.word, comment: r.comment, changed: u < look ? r.changed : '',
    print: u < 0.8 ? '······' : prints[r.file],
    lookup: u < look ? '' : r.hit ? 'hit' : 'miss',
    steps,
    shelf: (Object.keys(prints) as File[]).map(p => ({ print: prints[p], shown: stored(p), lit: p === r.file && u >= look && stored(p) })),
    says: ran ? r.word : '',
    say: r.lines[u < look ? 0 : u < act ? 1 : 2],
  }
}
