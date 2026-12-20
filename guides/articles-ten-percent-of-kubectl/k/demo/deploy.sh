#!/usr/bin/env bash
# bash demo/deploy.sh <seconds> <command...>
# Starts the command, lets it run for that many seconds, then plays the colleague and deploys
# api behind its back. Says whether the command was still alive at the end.
set -m
quiet=$1; shift
# let the last deploy finish clearing up first
until [ "$(kubectl get pods -l app=api -o name | wc -l)" -eq 2 ]; do sleep 1; done
"$@" &
pid=$!

alive_for() { # wait this many seconds, or stop early if the command quits
  local i
  for ((i = 0; i < $1 * 5; i++)); do
    kill -0 $pid 2> /dev/null || return 1
    sleep 0.2
  done
}
it_quit() {
  wait $pid
  echo "--- it quit, all by itself, with exit status $? ---"
  kubectl rollout status deploy api > /dev/null
  exit
}

alive_for "$quiet" || it_quit
echo "--- a colleague deploys ---"
kubectl rollout restart deploy api > /dev/null
kubectl rollout status deploy api > /dev/null &
rollout=$!
while kill -0 $rollout 2> /dev/null; do
  alive_for 1 || it_quit
done
echo "--- the deploy is finished ---"
alive_for 10 || it_quit
echo "--- it's still going. Ctrl-C ---"
kill -INT $pid
wait $pid 2> /dev/null
echo "--- it stopped, with exit status $? ---"
