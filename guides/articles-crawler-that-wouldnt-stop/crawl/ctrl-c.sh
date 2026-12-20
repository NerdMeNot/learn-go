#!/usr/bin/env bash
# ctrl-c.sh SECONDS PROGRAM [ARGS...]
#
# Runs PROGRAM, presses Ctrl-C after SECONDS, and reports what happened. In a terminal,
# Ctrl-C sends the signal SIGINT to the program; this script sends the same signal with
# kill. If the program is still running 3 seconds later, it presses Ctrl-C again, and a
# second after that it sends SIGQUIT (Ctrl-\), which makes a Go program print every
# goroutine's stack to stderr and exit.
set -m # job control: without it, bash starts a background program with SIGINT ignored
secs=$1
shift
"$@" &
pid=$!
sleep "$secs"

running() { kill -0 "$pid" 2>/dev/null; }
# Wait up to $1 tenths of a second for the program to exit.
wait_exit() { for _ in $(seq "$1"); do running || return 0; sleep 0.1; done; ! running; }

echo "--- Ctrl-C ---"
kill -INT "$pid"
if wait_exit 10; then
  echo "--- stopped within 1s of Ctrl-C ---"
elif wait_exit 20; then
  echo "--- stopped within 3s of Ctrl-C ---"
else
  echo "--- still running 3s after Ctrl-C. Ctrl-C again ---"
  kill -INT "$pid"
  if wait_exit 10; then
    echo "--- stopped after the second Ctrl-C ---"
  else
    echo "--- still running. Ctrl-\\ (SIGQUIT) ---"
    kill -QUIT "$pid"
  fi
fi
wait "$pid"
code=$?
if [ "$code" -gt 128 ]; then
  echo "--- killed by signal $(kill -l $((code - 128))) ---"
else
  echo "--- exit status $code ---"
fi
