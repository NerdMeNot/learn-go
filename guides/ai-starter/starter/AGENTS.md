# tally

A small Go command-line tool that counts lines, words and bytes, like `wc`.
Go 1.26, standard library only. `main.go` handles arguments and output;
everything else is in `internal/count`.

## Before you say a change is done

Run `task check`. CI runs the same command, so a pass here is a pass there.

- `task check`: lint (gofmt and goimports included), tests, `go mod tidy` drift
- `task test`: `go test -race -shuffle=on ./...`
- `task lint`: `golangci-lint run`
- `task fix`: `golangci-lint fmt`, which rewrites files to gofmt style
- one test while you work: `go test -race -run TestFiles ./internal/count`

If `task` or `golangci-lint` is not installed, say so and stop. Do not swap in
other commands and report a pass.

## Conventions

- Return errors; don't print or panic on them. Wrap with `%w` and a short
  prefix (`fmt.Errorf("count: %w", err)`), and compare with `errors.Is` or
  `errors.As`. Never discard one with `_ =`.
- Anything goroutines share goes behind a `sync.Mutex`. New concurrent code
  needs a test that runs it with several inputs at once, because the race
  detector only reports races that a test actually executes.
- Tests are table-driven for pure functions, use `t.TempDir()` for files, and
  never sleep or use the network.
- No new dependencies without asking.
- Names are short and don't repeat the package: `count.Stats`, not
  `count.CountStats`.

## Don't

- Don't edit `.golangci.yml`, `Taskfile.yml` or `.github/` to make a check
  pass. If a rule looks wrong, say which one and why, and ask.
- Don't add `//nolint`. If you think you need one, ask.
- Don't delete, skip or loosen a test to get to green.
- Don't change the `go` line in `go.mod`, or run `go get`, without asking.

## If `task check` fails

Fix the first error and run it again. If it fails on a clean checkout, before
your change, tell me instead of fixing code you weren't asked about.
