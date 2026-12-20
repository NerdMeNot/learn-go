# tally

A starter project: a tiny Go command-line tool with the checks already wired up.
Copy this folder, then:

1. Rename the module: `go mod edit -module github.com/you/yourthing`, and change the
   one import in `main.go` to match.
2. Install [Task](https://taskfile.dev/installation/) and
   [golangci-lint v2](https://golangci-lint.run/docs/welcome/install/).
3. Run `task check`. It should pass before you change anything.
4. Replace the code, and the first lines of `AGENTS.md`, with your own.

| File | What it's for |
| --- | --- |
| `go.mod` | the module and the Go version it needs |
| `.golangci.yml` | which linters and formatters run |
| `Taskfile.yml` | `task check`, the one command for "is this done?" |
| `.github/workflows/ci.yml` | runs `task check` on every push and pull request |
| `AGENTS.md` | instructions for an AI assistant; `CLAUDE.md` points Claude Code at it |
| `.editorconfig`, `.gitignore` | editor settings, files that stay out of git |
