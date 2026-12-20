# Learn Go (even with all your past baggage): plan

A Go course for people who already program in Python, TypeScript, Ruby, PHP, Java, Kotlin,
C#, C or C++. Built the way the Rust site is: every program, output, panic, race report and
tool message on the site comes from a real run in one pinned image, and the build fails if a
claim is false. Four weeks, in phases; the site can launch at the end of week 3.

Decided (28 November 2026): `learninggo.nerdmenot.in`, a separate repo `NerdMeNot/learn-go`
starting from a copy of the Rust site's tooling, Cloudflare Pages project `learninggo`, MIT.
Nine comparison languages, C and C++ kept separate.

## What is different from the Rust site

Rust's gotchas end in a compile error; Go's mostly compile and then go wrong while running.
So the gotcha model changes from "Rust refuses" to "Go runs it, and this is what happens":

| Kind | Example | Evidence on the page |
| --- | --- | --- |
| won't compile | unused variable or import, `:=` with nothing new on the left | the real `go build` error |
| panics | write to a nil map, nil pointer, index out of range, close of a closed channel | the real panic and stack trace |
| deadlock | unbuffered send with no receiver, `wg.Wait()` that never returns | "all goroutines are asleep - deadlock!" |
| data race | two goroutines on one map or counter | the real `-race` report |
| silently wrong | a typed nil in an interface is not `== nil`; `append` sharing a backing array; `defer` arguments evaluated early | output that differs from what the code seems to say |
| leak / hang | a goroutine blocked forever; `time.After` in a loop | goroutine counts from `runtime.NumGoroutine`, timing marked as varying |
| vet / staticcheck | a copied `sync.Mutex`, a `Printf` verb mismatch, unreachable code | the real tool message |

Version-dependent behaviour is shown by running both versions (e.g. the Go 1.22 loop-variable
change with `GOTOOLCHAIN` set to a pre-1.22 release, if it can be installed in the image).

## Learnings from the Rust site, built in from day one

**Search and reach**
- Every page: unique title with the search words people use ("Go for Python developers",
  "fatal error: all goroutines are asleep"), a description of 70–160 characters, canonical URL.
  `check-seo.py` in CI from the first commit.
- Sitemap with `<lastmod>` from git (CI checks out full history), 404 `noindex`, Course and
  BreadcrumbList structured data, IndexNow on every deploy (changed pages only, with the
  page-hash manifest and a named User-Agent so Cloudflare does not refuse it).
- **One page per runtime error message** (`/errors/assignment-to-entry-in-nil-map/`, ...):
  Go has no error codes, but its panic and fatal-error messages are among the most searched
  Go errors. Same design as the Rust error pages: the real message, a program that gets it,
  the habit from each language that leads there, the fix. Plus pages for common `go vet` and
  compiler messages.
- **A social card per page** (the gotcha: code that looks fine beside the real panic), not
  one card for the whole site. The Rust site never got this; do it from the start.
- The game from launch day: **"Will it run?"**, five a day, easy to hard, with outcomes
  *runs*, *won't compile*, *panics*, *deadlocks or races*. Explanations when wrong, from the
  start.
- Home page: the "New" spotlight and the daily game above the lesson list; AI named as AI.
- Launch plan written before launch: Golang Weekly, r/golang, Gophers Slack, Show HN, and
  one post per source-language community (r/Python, r/ruby, r/PHP, r/java...).
- Google Search Console and Bing on launch day.

**Pipeline and CI**
- Freshness job with `settle.ts` from the start (noise ignored, `varies` sticky, a step's
  exit code kept while it still passes or fails the same way). Goroutine ids, addresses,
  timings and race-report line orders added to the normaliser.
- Clean-clone check before every push (the `*.log` ignore rule hid committed inputs once).
  `.gitignore` exceptions for sample inputs from the start.
- Every claim about another language backed by a run in that language, or by its docs.
  (Two Rust-site sentences written from memory were wrong; runs caught them.)
- Field-test session records summarised before commit (no local paths or usernames).
- Shared brief for writing agents kept in the repo (`CONTRIBUTING-CONTENT.md`), not in a
  scratch folder that can be cleared.

## The runner image

Go 1.27.x pinned, plus Python, Node/TypeScript, Ruby, PHP, Java, Kotlin, .NET, GCC (C and
C++), and `staticcheck` and `govulncheck` (pinned binaries). The race detector is part of Go.
linux/arm64, as now. Rust is dropped from the comparison set.

## Phase 1: weeks 1–3, enough to launch (about 32 lessons)

1. **Start here**: why Go and what it costs; how Go wants you to think (simple over clever,
   errors are values, share memory by communicating); install, `go mod init`, `go run`, `go
   build`; modules and packages; the toolchain (`go vet`, `gofmt`, `go test`).
2. **Syntax**: Go at a glance; declarations and `:=`; types and zero values; constants and
   `iota`; functions and multiple returns; control flow (only `for`; `switch` without
   fall-through).
3. **Data**: arrays vs slices; slices in depth (length, capacity, `append`, aliasing); maps
   (nil maps, iteration order, comma-ok); strings, bytes and runes; structs and embedding;
   pointers (and when Go copies).
4. **Behaviour**: methods and receivers (value vs pointer, method sets); interfaces (implicit,
   small; the typed-nil trap); type switches and assertions; generics (constraints, when not
   to); errors as values (`errors.Is/As`, wrapping with `%w`); `defer`, `panic` and `recover`.
5. **Concurrency**: goroutines; channels (buffered, unbuffered, closing, ranging); `select`;
   `sync` (Mutex, WaitGroup, Once); `context` and cancellation; the race detector; common
   deadlocks and leaks.
6. **Standard library**: `fmt`, `strings`, `strconv`; `os` and `io`; `encoding/json` (tags,
   unexported fields); `net/http` (server and client, closing bodies, timeouts); `time`;
   `slices` and `maps`; `testing`.

Each lesson: Go beside the reader's language, toolkit, a gotcha with a real run, exercises
with tests, a checkpoint per part. Plus at launch: "Go for Python / TypeScript / Ruby / PHP /
Java / Kotlin / C# / C and C++ developers" pages, the runtime-error pages, the game, a cheat
sheet.

## Phase 2: week 4 and after (advanced)

- **Concurrency, deeper**: the memory model; worker pools, pipelines, fan-out/fan-in;
  `errgroup`; rate limiting; `sync/atomic`; graceful shutdown.
- **Performance, with real tool output**: escape analysis (`go build -gcflags=-m`),
  allocations in benchmarks (`-benchmem`), `pprof` (CPU and heap), the GC and `GOGC` /
  `GOMEMLIMIT`, PGO, inlining.
- **The runtime**: the scheduler (G, M, P), stacks, `GOMAXPROCS`.
- **Advanced language**: range-over-func iterators; reflection; `unsafe`; cgo; build tags;
  `go:embed`; `go generate`.
- **Building with Go**: HTTP services (routing in `net/http`, middleware), databases
  (`database/sql`), CLIs, logging with `log/slog`, testing in depth (table tests, fuzzing,
  `httptest`, golden files).
- **Projects**: a CLI, a REST API, a concurrent crawler with cancellation, a worker queue.
- **Go with AI assistants**: the review checklist, guardrails (`go vet`, `staticcheck`,
  `-race`, `govulncheck` in CI), a starter template, a field test with tasks committed first.

## Week by week

| Week | Output |
| --- | --- |
| 1 | Repo, runner image, extract pipeline and CI ported and passing; site skeleton; Start here and Syntax parts; the gotcha components adapted to runtime outcomes |
| 2 | Data and Behaviour parts; runtime-error pages; checkpoints |
| 3 | Concurrency and Standard library parts; "Go for X" pages; the game; home page; SEO pass; launch |
| 4 | Advanced concurrency and performance; first projects; AI section; launch posts |
