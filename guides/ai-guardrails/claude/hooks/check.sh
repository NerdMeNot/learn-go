#!/usr/bin/env bash
# Claude Code Stop hook: don't let the assistant stop while `make check` fails.
# Exit 0 lets it stop. Exit 2 keeps it working, and Claude is shown stderr.
cd "${CLAUDE_PROJECT_DIR:-.}" || exit 0
cat >/dev/null # the hook's input (JSON on stdin); this script doesn't need it

# Nothing Go-shaped changed since the last commit: nothing to check.
if [ -z "$(git status --porcelain -- '*.go' go.mod go.sum .golangci.yml Makefile 2>/dev/null)" ]; then
  exit 0
fi

if out=$(make -k check 2>&1); then
  exit 0
fi
{
  echo "make check failed, so this isn't done. The last lines of its output:"
  echo "$out" | tail -n 60
} >&2
exit 2
