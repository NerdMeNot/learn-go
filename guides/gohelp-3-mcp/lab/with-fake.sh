#!/bin/sh
# with-fake.sh SCENARIO COMMAND [ARGS...]
# Starts fakeclaude (the stand-in for the Messages API) with that scenario on a free port, runs the command with
# ANTHROPIC_BASE_URL pointing at it and a made-up key, then stops fakeclaude. Pages hide this wrapper.
set -u
scenario=$1; shift
log=$(mktemp)
fakeclaude -addr 127.0.0.1:0 -scenario "$scenario" -gap 5ms >"$log" 2>&1 &
pid=$!
for i in $(seq 1 50); do grep -q listening "$log" && break; sleep 0.1; done
addr=$(sed -n 's/^fakeclaude listening on \([^ ]*\) .*/\1/p' "$log")
ANTHROPIC_API_KEY=stand-in-key ANTHROPIC_BASE_URL="http://$addr" "$@"
rc=$?
kill "$pid" 2>/dev/null
wait "$pid" 2>/dev/null
exit $rc
