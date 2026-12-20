// The ten languages on the site: display name, the file a reader would save the program
// as, the command they would run, and the colour token for tabs and chips. Go is the
// language taught; the other nine are the ones readers come from.
// Shared by the extract script and the components so the two never disagree.

export type Lang = 'go' | 'python' | 'typescript' | 'ruby' | 'php' | 'java' | 'kotlin' | 'csharp' | 'c' | 'cpp'
/** How a program is run: Go's race detector, the older Go, vet + staticcheck, `go test`;
 *  GCC's AddressSanitizer or ThreadSanitizer. `gotest` and `gotest121` are test snippets: a
 *  package and its _test.go files, run with `go test` and the snippet's flags (Go 1.27 or 1.21.13). */
export type Mode = 'race' | 'go121' | 'vet' | 'test' | 'gotest' | 'gotest121' | 'asan' | 'tsan'

export const OTHERS = ['python', 'typescript', 'ruby', 'php', 'java', 'kotlin', 'csharp', 'c', 'cpp'] as const satisfies readonly Lang[]
export type Other = (typeof OTHERS)[number]

export const LANG: Record<Lang, { name: string; file: string; cmd: string; color: string; hl: string; tagline?: string }> = {
  go: { name: 'Go', file: 'main.go', cmd: '$ go run .', color: 'var(--lr-go)', hl: 'go' },
  python: { name: 'Python', file: 'main.py', cmd: '$ python3 main.py', color: 'var(--lr-python)', hl: 'python', tagline: 'dynamic types, None, exceptions' },
  typescript: { name: 'TypeScript', file: 'main.ts', cmd: '$ tsc --strict --module nodenext --types node main.ts && node main.js', color: 'var(--lr-ts)', hl: 'typescript', tagline: 'undefined, async/await, npm' },
  ruby: { name: 'Ruby', file: 'main.rb', cmd: '$ ruby main.rb', color: 'var(--lr-ruby)', hl: 'ruby', tagline: 'blocks, nil, everything is an object' },
  php: { name: 'PHP', file: 'main.php', cmd: '$ php main.php', color: 'var(--lr-php)', hl: 'php', tagline: 'arrays, null, Composer' },
  java: { name: 'Java', file: 'Main.java', cmd: '$ javac Main.java && java Main', color: 'var(--lr-java)', hl: 'java', tagline: 'classes, null, exceptions' },
  kotlin: { name: 'Kotlin', file: 'Main.kt', cmd: '$ kotlinc Main.kt -include-runtime -d main.jar && java -jar main.jar', color: 'var(--lr-kotlin)', hl: 'kotlin', tagline: 'null safety, coroutines' },
  csharp: { name: 'C#', file: 'Program.cs', cmd: '$ dotnet run', color: 'var(--lr-csharp)', hl: 'csharp', tagline: 'LINQ, async, nullable refs' },
  c: { name: 'C', file: 'main.c', cmd: '$ gcc -Wall -Wextra main.c -o main && ./main', color: 'var(--lr-c)', hl: 'c', tagline: 'malloc, free, raw pointers' },
  cpp: { name: 'C++', file: 'main.cpp', cmd: '$ g++ -std=c++20 -Wall -Wextra main.cpp -o main && ./main', color: 'var(--lr-cpp)', hl: 'cpp', tagline: 'RAII, templates, smart pointers' },
}

/** The command shown above an output, which depends on how the program was run. */
export function commandFor(lang: Lang, mode?: Mode, code?: string): string {
  // Kotlin with coroutines: the runner puts kotlinx.coroutines (kotlinc's lib/) on both classpaths.
  if (lang === 'kotlin' && code?.includes('kotlinx.coroutines')) return '$ kotlinc -cp kotlinx-coroutines-core-jvm.jar Main.kt -include-runtime -d main.jar && java -cp main.jar:kotlinx-coroutines-core-jvm.jar MainKt'
  if (lang === 'go' && mode === 'race') return '$ go run -race .'
  if (lang === 'go' && mode === 'go121') return '$ go1.21.13 run .'
  if (lang === 'go' && mode === 'test') return '$ go test'
  if (lang === 'go' && mode === 'gotest') return '$ go test'
  if (lang === 'go' && mode === 'gotest121') return '$ go1.21.13 test'
  if (lang === 'c' && mode === 'asan') return '$ gcc -fsanitize=address -g main.c -o main && ./main'
  if (lang === 'c' && mode === 'tsan') return '$ gcc -fsanitize=thread -g main.c -o main && ./main'
  if (lang === 'cpp' && mode === 'asan') return '$ g++ -std=c++20 -fsanitize=address -g main.cpp -o main && ./main'
  if (lang === 'cpp' && mode === 'tsan') return '$ g++ -std=c++20 -fsanitize=thread -g main.cpp -o main && ./main'
  return LANG[lang].cmd
}

/** What happened when a gotcha's code ran in another language. Each is checked against the run. */
export type Status = 'runs' | 'wrong' | 'race' | 'crash' | 'hangs' | 'refuses' | 'none'

export const STATUS: Record<Status, { cls: 'ok' | 'warn' | 'bad' | 'no'; tick: string; chip: string; phrase: string }> = {
  runs: { cls: 'ok', tick: '✓', chip: '✓ runs', phrase: 'it runs fine' },
  wrong: { cls: 'warn', tick: '!', chip: '! runs · wrong answer', phrase: 'it runs but gives a wrong answer' },
  race: { cls: 'warn', tick: '!', chip: '! runs · data race', phrase: 'it runs but has a data race' },
  crash: { cls: 'warn', tick: '!', chip: '! fails at run time', phrase: 'it fails at run time' },
  hangs: { cls: 'warn', tick: '!', chip: '! hangs', phrase: 'it hangs' },
  refuses: { cls: 'bad', tick: '✗', chip: '✗ refused before it runs', phrase: 'it is refused before it runs' },
  none: { cls: 'no', tick: '–', chip: 'no equivalent', phrase: '' },
}

/**
 * What Go does with a gotcha's code. Rust's gotchas all end in a compile error; most of Go's
 * compile and then go wrong while running, so the kind says how. The extract checks each
 * kind against the real run (see `checkKind` in website/scripts/extract.ts).
 */
export type Kind = 'compile' | 'panic' | 'deadlock' | 'race' | 'wrong' | 'leak' | 'vet'

export const KIND: Record<Kind, { label: string; short: string; chip: string; goes: string; text: string; reveal: string }> = {
  compile: {
    label: "Go won't build it.", short: "Won't compile", chip: "✗ won't compile", goes: "Go won't build it",
    text: "You don't even get to run it. Often it's something your old language would have left to a linter, like a variable you never used, or a type that's nearly right.",
    reveal: 'What does the compiler say?',
  },
  panic: {
    label: 'Builds fine. Panics when it runs.', short: 'Panics', chip: '! builds · panics', goes: 'Go builds it, then it panics',
    text: 'It compiles, you feel good, you run it, and it falls over with a stack trace. Nil maps, nil pointers, asking for item five of a list of three.',
    reveal: 'What happens when it runs?',
  },
  deadlock: {
    label: 'Builds fine. Deadlocks when it runs.', short: 'Deadlocks', chip: '! builds · deadlocks', goes: 'Go builds it, then it deadlocks',
    text: 'Everybody is waiting for somebody else to go first. If main is stuck in there with all the rest, Go notices and stops the program: "all goroutines are asleep".',
    reveal: 'What happens when it runs?',
  },
  race: {
    label: 'Builds fine. A data race, found by -race.', short: 'Data race', chip: '! builds · data race', goes: 'Go builds it, and the race detector finds a data race',
    text: 'Two goroutines touch the same memory and at least one of them is writing. It might even print the right answer, which is the worst part. `go run -race` will tell you.',
    reveal: 'What does the race detector say?',
  },
  wrong: {
    label: 'Builds and runs. Quietly does something else.', short: 'Silently wrong', chip: '! runs · not what it says', goes: 'Go runs it and prints something else',
    text: 'No error, no crash, no warning. It finishes happily and prints something your code never seemed to say. These are the ones that get you.',
    reveal: 'What does it really print?',
  },
  leak: {
    label: 'Builds and runs. Leaves goroutines behind.', short: 'Leaks', chip: '! runs · leaks goroutines', goes: 'Go runs it, and goroutines are left behind',
    text: 'It works! And behind it there are goroutines that will wait on a channel or a timer forever, holding on to their memory.',
    reveal: 'What do the goroutine counts say?',
  },
  vet: {
    label: 'Builds and runs. go vet catches it.', short: 'vet catches it', chip: '! builds · vet warns', goes: 'Go builds it, and go vet or staticcheck flags it',
    text: "The compiler's fine with it, but `go vet` or staticcheck has seen this before and wants a word. It's almost always a mistake.",
    reveal: 'What do the checkers say?',
  },
}

/** How a reader's language relates to a Go gotcha: the badge colour on the gotcha. */
export type Relation = 'go-only' | 'same-trap' | 'caught-earlier' | 'no-equivalent'

export const PARTS = [
  { id: 'syntax', label: 'Syntax' },
  { id: 'data', label: 'Data' },
  { id: 'behaviour', label: 'Behaviour' },
  { id: 'conventions', label: 'Conventions' },
  { id: 'concurrency', label: 'Concurrency' },
  { id: 'concurrency-depth', label: 'Concurrency in depth' },
  { id: 'std', label: 'Standard library' },
  { id: 'testing', label: 'Testing' },
  { id: 'performance', label: 'Performance and memory' },
  { id: 'further', label: 'Going further' },
] as const

/** The "Go for X developers" page for each language. C and C++ share one. */
export const PHRASEBOOK: Record<Other, { slug: string; title: string }> = {
  python: { slug: 'python', title: 'Python' }, typescript: { slug: 'typescript', title: 'TypeScript' },
  ruby: { slug: 'ruby', title: 'Ruby' }, php: { slug: 'php', title: 'PHP' },
  java: { slug: 'java', title: 'Java' }, kotlin: { slug: 'kotlin', title: 'Kotlin' }, csharp: { slug: 'csharp', title: 'C#' },
  c: { slug: 'c-cpp', title: 'C and C++' }, cpp: { slug: 'c-cpp', title: 'C and C++' },
}
