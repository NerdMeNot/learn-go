# guides

The projects behind guide pages ("Start here", "Go for X developers", the standard library
tour, later "Building with Go"). The prose lives in
`website/src/content/docs/<track>/<id>.mdx`; everything a page shows as code or terminal
output comes from here. The four Start-here pages are working examples:
`first-project/` (the most complete), `how-go-thinks/`, `modules/` (downloads real
modules) and `why-go/`.

```
guides/<id>/
  guide.yaml      the sessions the page shows
  go/             a Go project the page is about: a complete module (go.mod, main.go, ...)
  <other>/        more projects, one per stage or idea (two/, pkgs/, ws/app + ws/greet, ...)
  snippet-*/      single files swapped into a project for one example (with `overlay:`)
```

Every folder is a separate project; a session names the one it starts from with `dir:`. A
folder name that does not exist (`dir: empty`) starts the session in an empty folder, for
`mkdir hello && cd hello && go mod init ...`.

## guide.yaml

```yaml
# A comment at the top saying what each folder is.
name: hello                  # shown in paths: /tmp/job/session -> /home/you/hello
sessions:
  run:                       # the name a page uses: <Session guide="first-project" run="run" />
    dir: go                  # the folder copied as the project
    overlay:                 # optional: files swapped in before the steps run
      main.go: snippet-vet/main.go
    pin: true                # optional: write the go.sum the session ends with into
                             #   guides/<id>/<dir>/ (only if that folder has none yet)
    external: true           # optional: the extract cannot run this one (it needs something outside the
                             # runner image); its own script records it, and --fresh keeps that run
    memory: 256m             # optional: run this session in its own container with this memory
                             #   limit and no swap, so a program can really be OOM-killed
    steps:
      - cmd: go run .        # run with bash, in the project folder
      - cmd: go vet ./...
        expect: fail         # ok (default) | fail | any; checked against the exit code
      - cmd: cat go.mod
        cwd: app             # optional: a subfolder of the project
      - cmd: CGO_ENABLED=1 go run -race .
        show: "$ go run -race ."   # what the page prints instead of the real command
      - cmd: go list -m golang.org/x/text@latest
        varies: true         # output changes between runs; the page says it is one run
      - cmd: go run ./server
        background: true     # keep running; continue once `ready` matches its output
        ready: listening on
      # raw: true            keep "go: downloading ..." lines (dropped by default)
      # timeout: 60          seconds (default 300)
```

Each step runs in a fresh `bash`, so `cd` does not carry over: use `cwd:` (and `show:` with
the `cd` the reader would type), or `&&` in one step. Steps of one session share the folder,
so a file one step writes is there for the next. Sessions do not share anything.

## What the runner does

- A session runs in the runner image (`learngo-runner:dev`, Go 1.27.5) in a fresh copy of its
  folder, under a pseudo-terminal, **with the network on**: sessions may `go get` from
  proxy.golang.org and run `govulncheck` against vuln.go.dev. (Lesson programs run with
  `GOPROXY=off`.) The module cache starts empty in every run.
- `CGO_ENABLED=0` for every step. The race detector needs cgo, so a `-race` step sets
  `CGO_ENABLED=1` in `cmd:` and hides it with `show:` (on a reader's machine cgo is on by
  default when a C compiler is installed).
- Output is shown with the runner's paths as a reader's: the project folder as
  `/home/you/<name>`, `/root/go` as `/home/you/go`; addresses are masked as in lessons.
- `bun run extract` (or `--only guide:<id>`) runs every changed session and writes
  `website/src/data/guides/<id>.json` (what the page shows) and `<id>.runs.json` (the cache).
  A step that fails when it should succeed, or succeeds with `expect: fail`, is a problem; the
  extract must end with 0 problems. Read the JSON: it is exactly what the page shows.
- Re-runs keep the committed text of a step when the new output differs only by noise
  (timings such as `0.001s`, addresses), and keep a `varies` step's committed run. A step is
  only compared with the committed step that has the same command.

## Recorded sessions and stories (the session player)

`record: true` on a session keeps each step's output as timed **frames** and its gauge readings.
A program prints `##gauge goroutines=412` lines only when `GAUGES=1` (the runner sets it for
recorded sessions); the runner removes them from the output. The step in `<id>.json` then has
`frames: [[ms, "whole lines\n"], ...]` and `gauges: {name: [[ms, value], ...]}` besides `out`,
and is treated as `varies` (the timing differs on every run, so the committed run is kept).
Never set `record: true` on a session that is not recorded: it is part of the cache key.

`story.yaml` next to `guide.yaml` is the script of a player: chapters of beats (`say`, `prompt`,
`reply`, `code`, `run`, `fail`, `gauge`, `note`, `pause`). The extract checks every reference
(transcript turn, file, session and step, gauge name, branch target; a `fail` text must appear in
the run before it) and writes the resolved story into `<id>.json` as `story`. Step numbers in a
`run` beat count from 1. Recorded assistant transcripts live in `transcripts/<id>.json`. See
`website/scripts/story.ts` for the format and `player-demo/` for an example using every beat.

## Dependencies

Name every version (`go get golang.org/x/text@v0.21.0`; never rely on the output of a bare
`@latest`), so a re-run resolves the same thing. A project that `require`s modules needs its
`go.sum` committed, or `go build` refuses ("missing go.sum entry"). To make one from a real
run, add a session the page does not show:

```yaml
  pin-vuln:
    dir: vuln
    pin: true
    steps:
      - cmd: go mod tidy
```

Run the extract twice: the first run writes `guides/<id>/vuln/go.sum`, the second runs the
other sessions against it. Commit the `go.sum`. A session that runs `go get` on purpose
should start without a `go.sum` and not pin, so it does not change its own input.

`govulncheck` reads a database that grows. A step whose output depends on it can change on a
later run; that is a real change for the freshness job to report, not noise.

## In a page

```mdx
import { Files, Remember, Session, Tree } from '../../../components/guide'

<Remember>The one line to take away.</Remember>
<Files guide="first-project" dir="go" files={['main.go', 'go.mod']} />      tabs if several
<Files guide="first-project" dir="two" files={['greet.go']} run="test" />    a file and its session
<Session guide="first-project" run="fmt" />                                  a terminal
<Session guide="first-project" run="fmt" only={[3, 4]} />                    some steps only (counted from 0)
<Tree guide="first-project" dir="pkgs" name="hello" notes={{ 'main.go': 'package main' }}
      extra={['hello']} hide={['go.sum']} />                                 the project's layout
```

A file swapped in with `overlay:` is shown from its own folder (`dir="snippet-vet"`,
`files={['main.go']}`), so give it the name it has in the project. `<ForLang only="python ruby">`
(from `components/lesson/ForLang.astro`) works on guide pages too, for text that only one
background needs.

## Rules for a page

- **Every file is complete.** A page may show an excerpt, but the project builds.
- **Every session runs.** If a page shows `go mod init hello`, a session ran it. If it starts a
  server and calls it with `curl`, the server step is `background: true` with a `ready:`
  pattern; where the page allows it, prefer client and server in one program with
  `httptest.NewServer` (see `why-go/binary`).
- **Commands are what a reader types.** Use `show:` only when the real command needs something
  the reader would not type.
- **Every Go file is gofmt-clean** (`bun run gofmt` formats `guides/` too). A file that is badly
  laid out on purpose is named `*.go.txt` so the formatter leaves it alone, swapped in with
  `overlay: { main.go: snippet-messy/main.go.txt }`, and shown with a `cat` step rather than
  `<Files>`. `gofmt -d` exits 1 when it finds a difference: mark that step `expect: fail`.
- **Prose quotes only what a session printed**, and claims about Go, other languages and
  tools link their official docs, opened. Only the Go column of a comparison table is run;
  say so under the table.
- **Inputs are committed.** A log or data file a program reads must not be caught by
  `.gitignore` (`*.log` is ignored except under `guides/**/logs/`): check with a clean clone.
- **Pages with dated facts** (versions, survey figures) say the date and end with a "How this
  page was checked" note, as `start/why-go.mdx` does.
- A page appears in the sidebar once its `.mdx` exists and its id is listed in
  `website/astro.config.mjs` (`docPages(...)`); the home page's path reads
  `website/src/lib/path.ts`.
