# Writing for Learn Go

The shared brief for anyone (person or AI agent) writing lessons or guide pages. It is kept
in the repo so it cannot be lost with a scratch folder. Read it, then
[lessons/README.md](lessons/README.md) (the exact folder format) and
[lessons/CHECKLIST.md](lessons/CHECKLIST.md). `lessons/02-declarations` (a basic
idea) and `lessons/20-channels` (a hard one) are the reference: copy their shape.

## The reader

Someone who already programs in Python, TypeScript, Ruby, PHP, Java, Kotlin, C#, C or C++
and is learning Go. They are not a beginner at programming; they are a beginner at Go, and
they carry habits from their language that Go either accepts, rejects, or quietly punishes.
Each lesson meets them where they come from.

## Step lessons (`layout: steps`): the shape the Learn lessons are moving to

`lessons/01-go-at-a-glance` is the pattern. Read its `lesson.mdx` before writing one. The owner
approved this shape on 2026-12-19: long is fine, but it has to be an easy, smooth read.

- **Reader:** someone who has programmed, and has written little or no Go. Do not assume they
  know any Go word you have not yet explained on this page or an earlier lesson.
- **One new idea per section.** A short heading in plain words, a sentence or two saying what we
  want to do, a small program (aim for under 20 lines) with its real output, then what happened
  and why, in that order. Then the next change.
- **Grow one example** through the lesson where you can, changing one thing at a time, so the
  reader only has to look at what is new.
- **Ask before showing** where the result is surprising: `<Snippet file="x.fail.go" guess />`
  folds the output away. Use it two to four times in a lesson, not on every program.
- Break things on purpose and read the real message together. That is where the gotcha goes.
- **Other languages stay out of the running text.** Where one behaves differently in a way that
  trips people, add `<Coming only="java kotlin">two or three sentences</Coming>`: it shows open,
  in that language's colour, and only to readers of those languages (folded notes were ignored).
  Because it is open, keep it short. At most four or five in a lesson. The page adds
  the side-by-side programs and the gotcha comparison, folded, at the end by itself, so do not
  repeat them. Every claim about another language must already be backed (rule 2).
- No comparison tables in the running text and no lists of edge cases. A detail that only an
  expert needs goes in a closed `<details>` with a plain summary, or is left out. A short table
  is fine as a recap once every row has been taught above it.
- Snippets are small and single-purpose. Delete the ones the page no longer uses.
- End with `## Your turn` (the `<Exercise>`s; every exercise must be solvable with what the page
  has taught) and `## What you can do now`, two or three sentences, linking the next lesson.
- In `lesson.yaml`: add `layout: steps`, and cut `intro` to two or three friendly sentences.
- **Set up the problem first.** Say why the reader would want this thing before showing it, in a
  small situation they can picture, and keep that one situation running through the lesson.
  Lesson 20 (channels) is the pattern for a concurrency idea.
- **Define every word before you use it** (blocked, buffer, deadlock, escape, interface), the
  intro included. A newcomer to concurrency or memory has no picture to hang a bare term on.

## The rules

1. **Real runs only. Nothing typed by hand.** Every program, output, panic, stack trace,
   race report, compiler or vet message on the site comes from a file in the repo that the
   extract built and ran in the runner image. Never paste output into prose; if a sentence
   quotes output, the snippet beside it printed exactly that.
2. **Every claim about another language is backed** by a run in that language (a comparison
   program or a snippet such as `dict-order.py`) or by its official documentation, linked.
   Memory is not a source: in the pilots, two sentences written from memory were false and
   the runs caught them (Kotlin does not warn about an unused local; PHP lets you write into
   an uninitialized typed array property).
3. **Every claim about Go is backed** by a program on the page, the specification, the Go
   blog, Effective Go, the release notes or pkg.go.dev, linked.
4. **The gotcha's kind is a checked claim.** `panic`, `deadlock`, `race`, `wrong`, `leak`,
   `vet` or `compile`: the extract fails if the real run disagrees. Each language's status is
   checked the same way.
5. **Output that varies says so.** Map order, goroutine scheduling, race reports and timings
   change between runs. The extract runs each program twice and marks varying output; the
   page then says it shows one real run. Do not "fix" a varying program by hiding the order;
   either sort (and say why) or let the page say it varies.
6. **Write like a friend who's great at Go explaining it across a desk, and enjoying it.** The
   references for this voice are `lessons/19-goroutines` (both files) and
   `website/src/content/docs/libraries/sonic.mdx`. Read one before you write.
   - Open on the problem, the surprise or the payoff, not on a definition.
   - Give a hard idea a picture before its name: a WaitGroup is a bouncer's clicker, a channel is
     a tray. Keep the picture technically true.
   - Before a surprising output, ask the reader what they think it will print. Then react to what
     it did print. Tell a gotcha as a story: the reasonable thing you did, what happened, why, the fix.
   - "You", "let's", "we" and the occasional "I" are all fine, and so is a dry joke. Contractions.
     Plain words. When the short explanation assumes knowledge, take the long way round.
   - Vary the template. Readers do many pages in a row, so the same opening or the same joke on
     every page reads as generated.
   - None of this loosens rules 1 to 3. No invented numbers, outputs or anecdotes, be fair to every
     language, and keep every caveat. No em dashes, no "it's not X, it's Y", no filler ("it's worth
     noting", "robust", "seamless", "delve", "powerful").
   - Put provenance (versions, dates, "every output is a real run") in one short line or the page's
     checked note, not in every opening.
7. **Descriptions are 70–160 characters**, with the words people search for (`description:`
   in lesson.yaml; check-seo fails the build otherwise). `seo_title:` is the fuller title for
   search ("Go maps: nil maps, comma ok, iteration order and concurrency").
8. **Every Go file is gofmt-clean and vet-clean** (except a `.vet.go` snippet or a `vet`
   gotcha, whose point is the finding). `bun run gofmt` formats everything in the image.
9. **Standard library only** in lessons. No network at run time (`GOPROXY=off`).
10. **Links open.** Every external link returns 200 when you write it; anchors exist.

## The commands

```sh
colima start                                       # on a Mac, if Docker is not running
docker build -t learngo-runner:dev tools/runner    # once (about 15 minutes)
cd website
bun install
bun run extract --only lessons    # build and run everything that changed; check every claim
bun run gofmt                     # format every .go file
cat src/data/extract-report.lessons.txt
```

The extract must report `0 problems`. Read the notes too (a varying output, a missing
`coming_from` line, a runtime message with no error note). Then read your lesson's JSON in
`website/src/data/lessons/<id>.json`, the exact data the page is built from.

## Working in parallel

`website/src/data/runs.json` is one file for every lesson, and the extract rewrites it. So:

- **One git worktree (or branch) per writer**, never two writers in one working tree.
- **Writers do not run `astro build`.** Parallel builds share `.astro/` and corrupt each other.
  The integrator builds, runs `check-links` and `check-seo`, and screenshots.
- **Merging:** take either side of a `runs.json` or `lessons.json` conflict, then run
  `bun run extract` once more. It re-runs only what is missing and rewrites both files.
- **Error notes:** `website/src/lib/error-notes.ts` is shared too. Add your notes at the end
  of the object; the integrator resolves the (textual) conflicts.

## Showing tests

Test files and `go test` output come from **test snippets**: a pair `name.go` + `name_test.go`
in `snippets/`, or a folder `snippets/name/`, run with `go test` and the flags their markers
and `test_flags:` give (`-v`, `-run`, `-race`, `-cover`, `-bench`, `-fuzz`). The extract checks
the outcome the name claims: `.fail` must exit 1 with `--- FAIL`, `.race` must report a race,
anything else must pass. Mark benchmarks and `-fuzz` runs in `output_varies:`; on the page,
fuzzing is otherwise shown only through seeds and a `testdata/fuzz` corpus replayed by plain
`go test`. [lessons/README.md](lessons/README.md#test-snippets-go-test) has the details.

## The gotcha kinds

| kind | What Go does | Evidence on the page |
| --- | --- | --- |
| `compile` | won't build: an unused variable or import, `:=` with nothing new on the left | the real `go build` error |
| `panic` | builds, then panics: a nil map, a nil pointer, an index out of range, closing a closed channel | the real panic and stack trace |
| `deadlock` | every goroutine waits | `fatal error: all goroutines are asleep - deadlock!` |
| `race` | two goroutines on one variable | the real `-race` report |
| `wrong` | runs, prints something other than what the code seems to say | the output beside `expected:` |
| `leak` | goroutines left blocked | counts from `runtime.NumGoroutine()` (`shows:` must match) |
| `vet` | the compiler accepts it, `go vet` or staticcheck does not | the real tool message |

Version-dependent behaviour (the Go 1.22 loop variable) is shown by running both:
`x.go121.go` runs under Go 1.21.13 with `go 1.21` in its go.mod; `x.go` under Go 1.27.5.

## Field tests and sessions

When a page reports what an AI assistant or a person did (later phases), summarise the
session records before committing them: no local paths, usernames or machine names. Name AI
as AI; never present text as a specific model's output unless it is a recorded, dated run.
