#!/usr/bin/env bash
# curl with a stopwatch: prints each line curl gets, and how many seconds in it got it.
start=$EPOCHREALTIME
stamp() {
  awk -v a="$start" -v b="$EPOCHREALTIME" -v line="$1" 'BEGIN { printf "%.0fs  %s\n", b - a, line }'
}
stamp "(you hit enter)"
curl -sSN "$@" 2>&1 | while IFS= read -r line; do stamp "$line"; done
stamp "(curl is finished)"
