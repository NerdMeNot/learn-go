#!/usr/bin/env bash
# e2e.sh N: the scripted end-to-end run of step N against fakeclaude, inside the runner image with no network.
# Prints a transcript (the commands, their output, their exit codes). README.md pastes these transcripts;
# run it again to check they are still true. Step 4 also needs the model (scripts/fetch-model.sh) and
# step 4's Postgres part runs through in-runner-pg.sh.
set -euo pipefail
here="$(cd "$(dirname "$0")/.." && pwd)"
n="${1:?usage: e2e.sh 1|2|3|4|4pg|5}"
case "$n" in
  4pg) runner="$here/scripts/in-runner-pg.sh"; step=step4 ;;
  *)   runner="$here/scripts/in-runner.sh"; step="step$n" ;;
esac
exec "$runner" "$step" sh -c '
set -u
exec 2>&1   # one stream, so that stdout and stderr keep their order (docker run keeps them apart)
mkdir -p /tmp/bin /tmp/work && cd /tmp/work
(cd /gohelp/fakeclaude && go build -o /tmp/bin/fakeclaude .) && (cd /gohelp/'"$step"' && go build -o /tmp/bin ./cmd/...)
export PATH=/tmp/bin:$PATH ANTHROPIC_API_KEY=stand-in-key ANTHROPIC_BASE_URL=http://127.0.0.1:8090
export HOME=/tmp/work
FAKE=
serve() { [ -n "$FAKE" ] && kill $FAKE 2>/dev/null; wait $FAKE 2>/dev/null; fakeclaude -addr 127.0.0.1:8090 "$@" >/tmp/fake.log 2>&1 & FAKE=$!; sleep 0.4; }
# run shows a command line, runs it, shows the exit code
run() { printf "\$ %s\n" "$*"; "$@"; echo "[exit $?]"; echo; }
sh_() { printf "\$ %s\n" "$1"; sh -c "$1"; echo "[exit $?]"; echo; }
trap "[ -n \"$FAKE\" ] && kill $FAKE 2>/dev/null; true" EXIT
'"$(cat "$here/scripts/e2e-$n.sh")"
