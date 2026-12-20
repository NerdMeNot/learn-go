# pulse

Go 1.27. One package, `package main`.

## Before you say a change is done

Run `make check` and read the whole output. It runs gofmt, go vet, staticcheck,
golangci-lint, and `go test -race -shuffle=on`. Say what it printed. If it
fails, fix the code and run it again.

- Don't edit `.golangci.yml`, the Makefile or `.github/` to make a failure go away.
  If you think a rule is wrong, say so and stop.
- A `//nolint` needs a linter name and a reason, and the reason must be true.
- Don't delete or weaken a test to get green. If a test is wrong, say why.
- A new behaviour gets a test that checks what the ticket asked for, and you
  have seen it fail first.

## Things only we know

- `Watcher.CheckAll` and `Start` are called from several goroutines.
- Everything that talks to the network takes a `context.Context` and honours it.
