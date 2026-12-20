# Learn Go (even with all your past baggage)

A Go course for people who already know another language, at
[learninggo.nerdmenot.in](https://learninggo.nerdmenot.in). Each lesson puts a Go program
beside the same program in Python, TypeScript, Ruby, PHP, Java, Kotlin, C#, C or C++, then
runs a piece of Go that looks fine and shows what really happens: the build error, the
panic, the deadlock, the race report or the wrong answer.

A sister of [Learn Rust](https://learningrust.nerdmenot.in), built with the same engine.
The plan is in [PLAN.md](PLAN.md); the brief for anyone writing lessons is
[CONTRIBUTING-CONTENT.md](CONTRIBUTING-CONTENT.md).

## The one rule

**Nothing on the site is typed by hand.** Every program, output, panic, race report and tool
message comes from building and running a real file in this repo, inside one pinned Docker
image (`tools/runner`) that holds Go and the nine other toolchains. Every claim a lesson
makes ("this panics", "the race detector reports it", "this prints something else", "this
fails in Python") is checked against that run, and the build fails if one is false.

## What is in the repo

```
lessons/NN-<id>/    one lesson: lesson.yaml (the prose), lesson.mdx (toolkit, deeper, practice),
                    main.go and the same program in nine languages, gotcha/, snippets/, exercises/
guides/<id>/        the projects and terminal sessions behind guide pages (none yet)
tools/runner/       the Docker image every program runs in, and run.py
website/            the site: Astro + Starlight, deployed to Cloudflare Pages
```

## Working on it

Tool versions for the website are pinned in `.prototools` (Node, bun). With
[proto](https://moonrepo.dev/proto): `proto install`. You also need Docker (on a Mac,
`colima start` first). Go itself runs inside the image.

```sh
docker build -t learngo-runner:dev tools/runner   # once, and after changing it (~15 min)

cd website
bun install
bun run extract                 # run what changed, check every claim
bun run extract --only lessons  # or --only guide:<id>
bun run gofmt                   # gofmt -w every .go file in lessons/ and guides/ (in the image)
bun run dev                     # http://localhost:4321
bun run build && bun run check-links && bun run check-seo
```

`bun run extract` caches results by a hash of the program and the runner, in
`website/src/data/runs.json` and `website/src/data/guides/<id>.runs.json`. Those files are
committed, so the site builds without Docker. `--fresh` ignores the cache; `--check` exits
non-zero if any claim is false. The report of what it found is
`website/src/data/extract-report*.txt`.

### Upgrading a toolchain

Bump the version (and checksum) in `tools/runner/Dockerfile`, rebuild the image, run
`bun run extract`, and review the diff of `website/src/data/`. Messages and stack-trace
offsets change between releases; that diff is the review. Any change to a non-comment line of
the Dockerfile or run.py re-runs every program.

## The runner image

linux/arm64, on `debian:trixie-slim` pinned by digest:

| Tool | Version | From |
| --- | --- | --- |
| Go | 1.27.5 | go.dev release, SHA-256 checked, in `/usr/local/go` |
| Go (older) | 1.21.13, as `go1.21.13` | go.dev release, SHA-256 checked, in `/usr/local/go1.21.13` |
| staticcheck | 2026.2.2 (v0.8.2) | `go install`, pinned module version |
| govulncheck | v1.10.0 | `go install`, pinned module version |
| Python | 3.13.5 | Debian package, pinned revision |
| TypeScript on Node | 7.0.2 on 24.22.1 | npm / nodejs.org |
| Ruby | 4.0.9 | ruby-lang.org tarball, SHA-256 checked, built from source |
| PHP | 8.6.0 (CLI) | php.net tarball, SHA-256 checked, built from source |
| Java | Temurin 25.0.5+8 | Adoptium |
| Kotlin | 2.4.21 | JetBrains release |
| .NET | 10.0.402 | dotnet-install |
| GCC (C, C++) | 14.2.0 | Debian package, pinned revision |

The race detector needs cgo, so `-race` runs build with `CGO_ENABLED=1` (GCC is in the image);
everything else builds with `CGO_ENABLED=0`. `GOTOOLCHAIN=local` and `GOPROXY=off` for lesson
programs: no toolchain or module is ever downloaded behind a run's back.

## Known limits

- **Not run:** `go get` of real modules inside lessons (lessons use the standard library
  only; guides may use modules and record `go.sum`), debuggers, browsers.
- **Best effort, and labelled:** `fatal error: concurrent map writes` is the runtime's own
  best-effort check; a snippet that shows it could, on a rare run, survive. Freshness would
  report that.
- **Not ported from the Rust site yet:** the daily game (week 3), guide gotchas, guide pages
  on the error index, social cards per page.

## CI

- **site.yml**: on every push. Re-checks every claim from the committed results (no Docker),
  checks the generated data is committed, builds, checks links and SEO basics, and deploys
  `main` to Cloudflare Pages (project `learninggo`), then tells IndexNow what changed.
- **freshness.yml**: run by hand, after changing toolchains, the runner or many versions. Rebuilds the image, re-runs every program
  from scratch on an ARM runner, and fails if any shown output changed (noise excepted, see
  `website/scripts/settle.ts`).

Outputs are made on linux/arm64, locally and in CI.

Not affiliated with the Go project or Google. MIT licence.
