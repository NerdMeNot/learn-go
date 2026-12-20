# lessons

One folder per lesson: `lessons/NN-<id>/`, shown at `/learn/<id>/`. Read
[CONTRIBUTING-CONTENT.md](../CONTRIBUTING-CONTENT.md) first, then [CHECKLIST.md](CHECKLIST.md).
`02-declarations` (a basic idea) and `20-channels` (a hard one) are the reference: copy their shape.

Every program, output, panic and error message the site shows comes from building and running a
file in here, never from typing. `cd website && bun run extract --only lessons` runs them all in
the runner image and checks every claim. It must report `0 problems`.

## Folder numbers

The lesson number on the site is the folder's position in sorted order, so gaps are fine. Use
these numbers (PLAN.md, phase 1), so lessons written in parallel land in the right place:

| Part (`part:`) | Folders |
| --- | --- |
| Syntax (`syntax`) | `01-go-at-a-glance`, `02-declarations`, `03-types-zero-values`, `04-constants-iota`, `05-functions`, `06-control-flow` |
| Data (`data`) | `07-arrays-slices`, `08-slices-in-depth`, `09-maps`, `10-strings-bytes-runes`, `11-structs-embedding`, `12-pointers` |
| Behaviour (`behaviour`) | `13-methods`, `14-interfaces`, `15-type-switches`, `16-generics`, `17-errors`, `18-defer-panic-recover` |
| Behaviour, interfaces (`behaviour`) | `14a-interfaces-in-practice` |
| Conventions (`conventions`) | `18a-naming`, `18b-constructors-options`, `18c-package-design`, `18d-error-log-style` |
| Concurrency (`concurrency`) | `19-goroutines`, `20-channels`, `21-select`, `22-sync`, `23-context`, `24-race-detector`, `25-deadlocks-leaks` |
| Behaviour, in depth (`behaviour`) | `16a-generics-in-depth`, `16b-iterators` |
| Concurrency in depth (`concurrency-depth`) | `25a-memory-model-atomics`, `25b-pool-cond-map`, `25c-scheduler`, `25d-worker-pools-pipelines`, `25e-testing-concurrency`, `25f-shutdown-structured` |
| Standard library (`std`) | `26-fmt-strings-strconv`, `27-os-io`, `28-encoding-json`, `29-net-http`, `30-time`, `31-slices-maps`, `32-testing` |
| Testing (`testing`) | `32-testing` (moved here), `32a-test-organisation`, `32b-test-doubles`, `32c-http-golden-files`, `32d-benchmarks-profiles` |
| Performance and memory (`performance`) | `33-allocations-escape-analysis`, `33a-garbage-collector`, `33b-memory-layout`, `33c-profiling-in-depth`, `33d-inlining-pgo`, `33e-unique-weak-cleanup` |

"Start here" pages are guide pages (`website/src/content/docs/start/*.mdx` + `guides/<id>/`), not lessons.

## The three layers

| Layer | What it gives the reader | Where it lives |
|---|---|---|
| **1. The quick comparison** | Go next to the reader's language, what's different, and the gotcha. Two minutes. | `lesson.yaml` + `main.go`, `main.py`, … + `gotcha/` + `faq-N/` |
| **2. The toolkit** | Everything they'll use day to day, each with a real program and its real output. | `lesson.mdx` + `snippets/` |
| **3. Going deeper** | How it works underneath, compared with their language, and the cases they'll meet later. | `lesson.mdx` + `snippets/` |
| **Practice** | Two or three exercises with tests, then where to read more. | `lesson.mdx` + `exercises/` |

## Files

```
lessons/NN-<id>/
  lesson.yaml              layer 1 prose: title, seo_title, part, description, intro,
                           coming_from (all nine languages), notes, gotcha, faq, output_varies
  main.go                  the Go program (package main). Built and run with `go run .` in a
                           module made by `go mod init example`.
  main.py main.ts main.rb main.php Main.java Main.kt Program.cs main.c main.cpp
                           the same program in the nine other languages (Java: `public class
                           Main`; Kotlin: `fun main()`; C#: top-level statements)
  gotcha/main.go           Go code that looks fine; lesson.yaml's gotcha.kind says what happens
  gotcha/fixed.go          the fix: must build, run with exit 0, and be vet-clean
                           (for kind race: clean under -race; for kind vet: staticcheck-clean;
                           for kind wrong: prints exactly gotcha.expected)
  gotcha/main.py, ...      the same code in the other languages, each with a status in lesson.yaml
  faq-N/main.go, bad.go    a question's programs: main.go must run; bad.go must go wrong
  lesson.mdx               layers 2 and 3, and practice
  snippets/<name>.<ext>    a program the page shows (markers below)
  snippets/check-*.go      run by the extract but never shown: asserts that back a table's cells
  exercises/<name>.go            the starter: builds, and its tests fail. Missing parts are
                                 `panic("TODO: a short hint")`
  exercises/<name>.solution.go   passes the same tests
  exercises/<name>_test.go       the tests, run with `go test` against both
```

### Snippet markers (`name.<marker>.go`)

| File | Run with | Must |
|---|---|---|
| `x.go` | `go run .` | build, exit 0, gofmt-clean, vet-clean |
| `x.fail.go` | `go build` | fail to build; the page shows the compiler's message |
| `x.panic.go` | `go run .` | exit 2 printing `panic:` or `fatal error:` (a nil map, an index, `concurrent map writes`) |
| `x.deadlock.go` | `go run .` | print `fatal error: all goroutines are asleep - deadlock!` |
| `x.race.go` | `go run -race .` | print `WARNING: DATA RACE` |
| `x.racefree.go` | `go run -race .` | exit 0 with no race reported |
| `x.vet.go` | `go vet .` and `staticcheck ./...`, then `go run .` | have at least one finding; both outputs are shown |
| `x.go121.go` | `go1.21.13 run .` (go.mod says `go 1.21`) | as `x.go`; combine: `x.go121.panic.go` |
| `x.go` + `x_test.go`, or `x/` | `go test` | see "Test snippets" below |
| `x.py`, `x.ts`, `x.rb`, `x.php`, `x.java`, `x.kt`, `x.cs`, `x.c`, `x.cpp` | that language | exit 0 |
| `x.fail.<ext>` | | not compile (Python, Ruby, PHP: raise or exit non-zero) |
| `x.crash.<ext>` | | compile, then fail at run time |
| `x.asan.c`, `x.tsan.cpp` | GCC sanitizers | (combine with `crash`) |

### Test snippets (`go test`)

A lesson about tests shows test files and what `go test` prints. A **test snippet** is a package
with its tests, in one of two shapes:

- a pair in `snippets/`: `double.fail.go` and `double.fail_test.go` (the same name, markers
  included). The page shows them as `double.go` and `double_test.go`; write
  `<Snippet file="double.fail_test.go" />`.
- a folder `snippets/<name>/` with any `.go` files and, if needed, a `testdata/` folder (a fuzz
  corpus, input files). Write `<Snippet file="<name>" />`.

They are run with `go test` in a module made by `go mod init example`, after `gofmt -l` and
`go vet`. The page shows every file, then the command and its real output.

| Marker (in the pair's or folder's name) | Runs | Must |
|---|---|---|
| none | `go test` | exit 0 |
| `fail` | `go test` | exit 1 with a `--- FAIL` line (a test that is meant to fail) |
| `race` | `go test -race` | report `WARNING: DATA RACE` |
| `racefree` | `go test -race` | exit 0, no race |
| `go121` | `go1.21.13 test` (go.mod says `go 1.21`) | as above |
| `vet` | as above | `go vet` reports something (shown above the output) |
| `v`, `cover`, `bench` | adds `-v`, `-cover`, `-bench=. -run=^$` | |

Any other flags go in lesson.yaml, by the snippet's key:

```yaml
test_flags:
  table.run.fail_test.go: ["-v", "-run", "TestSlug/accents"]
  discover.fail_test.go: ["-fuzz=FuzzReverse", "-fuzztime=5s"]
```

Timings (`(0.00s)`, `ok example 0.003s`, `ns/op`), a fuzz run's progress lines and file names,
and a benchmark's iteration count are set aside when two runs are compared. Benchmarks and
`-fuzz` runs still change between runs and machines: list them in `output_varies:`. Show a
`-fuzz` discovery at most once, with a short `-fuzztime`; every other fuzz snippet replays its
seeds (`f.Add`) and `testdata/fuzz/` corpus with plain `go test`, which is deterministic.

A lesson's own Go program can be a test too: put `main_test.go` beside `main.go`, and the
quick comparison runs `go test -v` (or `test_flags: { main: [...] }`) and shows both files.

Each Go program runs twice. If the two runs differ once goroutine numbers, addresses and timings
are set aside (map order, a race), the page says "this output changes from run to run" by itself.
Output that differs between machines but not between runs: list the file in `output_varies:`.

## The gotcha

```yaml
gotcha:
  title: "Writing to a map you only declared"
  kind: panic            # compile | panic | deadlock | race | wrong | leak | vet
  shows: "^panic: assignment to entry in nil map"   # optional: a regex the real output must match
  expected: "..."        # kind wrong only: what the code seems to print (the real output must differ,
                         # and fixed.go must print exactly this)
  looks_fine: why someone from another language would write this
  go_does: what Go does with it (the run is shown under "What happens when it runs?")
  why: why Go works this way, and the fix in a sentence
  langs:
    python: { status: crash, says: "..." }   # runs | wrong | race | crash | hangs | refuses | none
    ...                                      # one entry per language; every status but none needs a file
```

The extract checks each kind against the real run of `gotcha/main.go`:

| kind | What the run must show |
|---|---|
| `compile` | the build fails |
| `panic` | exit status 2 and a `panic:` or `fatal error:` line |
| `deadlock` | exit 2 and `fatal error: all goroutines are asleep - deadlock!` |
| `race` | run with `-race`: `WARNING: DATA RACE` |
| `wrong` | exit 0, and the output differs from `expected:` |
| `leak` | exit 0 (or never finishes), and `shows:` (the goroutine counts) matches |
| `vet` | builds, and `go vet` or staticcheck reports something |

And each language's status against its run: `runs`/`wrong` exit 0, `crash` fails at run time,
`refuses` does not compile (or, for Python, Ruby and PHP, fails), `hangs` times out, `race`
compiles (with `mode: tsan` for C/C++, ThreadSanitizer must report). `none` needs no file.

## In lesson.mdx

No imports needed. These components are available:

- `<Snippet file="nil-map.panic.go" />` shows a program from `snippets/` with its real output,
  coloured. Optional: `title`, `mark={[3, 4]}` to highlight lines, `hideOutput`.
- `<Exercise name="word-count" title="Count the words">what to do</Exercise>`: the starter, the
  tests and what `go test` says about the starter, and the solution folded away.
- `<ForLang only="java kotlin csharp">…</ForLang>` shows a passage only to readers coming from
  those languages (python, typescript, ruby, php, java, kotlin, csharp, c, cpp).
- `<Memory stack={[…]} heap={[…]} caption="…" />` draws variables and what they point to (see
  the comment at the top of `website/src/components/lesson/Memory.astro`). Back every diagram
  with a snippet that prints the same facts.
- `<Aside type="tip" title="…">…</Aside>` for a side note. (`:::tip` does not work here.)
- Mark each layer with `<p class="lr-layer" id="layer-toolkit">The toolkit</p>`
  (`layer-deeper` "Going deeper", `layer-practice` "Practice"). Then use `##` headings.

## Error pages

A runtime message that a lesson's Go output shows (`panic: ...`, `fatal error: ...`) is listed
on `/errors/` by itself. The extract notes any that has no plain-language note yet: add one to
`website/src/lib/error-notes.ts`. A note with a `name` gets its own page,
`/errors/<slug>/`; the build fails if no program on the site produces that message. Compiler
and vet messages are listed only when a note names them (with `match:` for messages that
carry an identifier, like `declared and not used: x`).

**Only the person integrating runs `astro build`.** Parallel builds share `.astro/` and corrupt
each other. Writers run the extract and read the JSON in `website/src/data/lessons/<id>.json`.
