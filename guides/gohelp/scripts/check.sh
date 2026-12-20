#!/usr/bin/env bash
# check.sh: everything the brief calls done, in one go, in the runner image with no network.
#   gofmt (only inside guides/gohelp), go build, go vet, go test -race for fakeclaude and each step; the
#   PostgreSQL tests of step 4 and 5 against a real PostgreSQL+pgvector (scripts/in-runner-pg.sh); and a check
#   that the code each step inherits from the one before is still byte-for-byte the same.
set -euo pipefail
here="$(cd "$(dirname "$0")/.." && pwd)"
cd "$here"
fail=0
for m in fakeclaude step1 step2 step3 step4 step5; do
  echo "== $m"
  scripts/in-runner.sh "$m" sh -c '
    out="$(gofmt -l .)"; [ -z "$out" ] || { echo "gofmt would change:"; echo "$out"; exit 1; }
    go build ./... && go vet ./... && go test -race -count=1 -timeout 300s ./...' || fail=1
done
for m in step4 step5; do
  echo "== $m (PostgreSQL)"
  scripts/in-runner-pg.sh "$m" sh -c 'go test -race -count=1 -timeout 300s -v ./internal/rag/pgstore 2>&1 | grep -E "^(--- |ok|FAIL|PASS)"' || fail=1
done
echo "== inherited code is unchanged from step to step"
same() { # same A B PATH...
  a="$1"; b="$2"; shift 2
  for p in "$@"; do diff -r "$a/$p" "$b/$p" >/dev/null || { echo "DIFFERS: $a vs $b: $p"; fail=1; }; done
}
same step1 step2 internal/claude internal/sse
same step2 step3 internal/claude internal/sse internal/agent internal/tools
same step3 step4 internal/claude internal/sse internal/agent internal/tools internal/mcp internal/godoc cmd/godoc-mcp
same step4 step5 internal/claude internal/sse internal/agent internal/tools internal/mcp internal/godoc internal/rag internal/minilm internal/voyage cmd/godoc-mcp
echo "== gofmt over the whole folder"
out="$(scripts/in-runner.sh . sh -c 'gofmt -l . 2>&1 | grep -v "^\.modcache" || true')"
[ -z "$out" ] || { echo "$out"; fail=1; }
[ $fail = 0 ] && echo "ALL GOOD" || { echo "SOMETHING FAILED"; exit 1; }
