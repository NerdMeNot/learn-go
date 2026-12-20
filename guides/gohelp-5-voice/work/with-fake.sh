#!/bin/sh
# sh with-fake.sh SCENARIO COMMAND...: start fakeclaude on port 8080 with scenarios/SCENARIO.json, run COMMAND
# with ANTHROPIC_BASE_URL pointing at it, then stop fakeclaude. A fresh server for every command means the
# scenario starts from its first turn every time.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
scenario=$1; shift
[ -x "$here/bin/fakeclaude" ] || (cd "$here/fakeclaude" && go build -o "$here/bin/fakeclaude" .)
log="${TMPDIR:-/tmp}/fakeclaude.log"
: >"$log"
"$here/bin/fakeclaude" -addr 127.0.0.1:8080 -scenario "$here/scenarios/$scenario.json" >"$log" 2>&1 &
pid=$!
trap 'kill $pid 2>/dev/null; wait $pid 2>/dev/null || true' EXIT
until grep -q "listening on" "$log"; do sleep 0.05; done
ANTHROPIC_BASE_URL=http://127.0.0.1:8080 ANTHROPIC_API_KEY=any-string-will-do "$@"
