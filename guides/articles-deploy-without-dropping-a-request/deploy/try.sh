#!/usr/bin/env bash
# try.sh PROGRAM HOW
#
# Starts the server (PROGRAM is one of the folders: naive, wait, ...), sends it an order
# every 10ms, and three seconds in deploys a new version of it. HOW is how it deploys:
#
#   restart   stop v1, wait until it has gone, start v2
#   overlap   start v2 next to v1, wait until v2 is listening, then stop v1
#   signal    send v1 a SIGHUP, and leave the rest to v1
#   broken    the same, but v2 comes with a config.json that has a typo in it
#   twenty    the same as signal, twenty times in a row, while the orders keep coming
program=$1 how=$2
last=2 howlong=8s
[ "$how" = twenty ] && last=21 howlong=60s

mkdir -p bin
go build -o bin/load ./load || exit 1
for n in $(seq "$last"); do
  go build -ldflags "-X example.com/deploy/app.Version=v$n" -o "bin/v$n" "./$program" || exit 1
done
install_version() { cp "bin/v$1" server.new && mv server.new server; }
logged() { grep -q "^$1" server.log; }
say() { sleep 0.3; echo "--- $* ---"; }

rm -f charges.txt server.pid
: > server.log
# Starts ./server, keeping what it logs in server.log and (except when there are twenty
# deploys' worth of it) showing it here as it happens, indented. Leaves its pid in $!
start_server() {
  if [ "$how" = twenty ]; then
    ./server >> server.log 2>&1 &
  else
    ./server > >(tee -a server.log | sed -u 's/^/    /') 2>&1 &
  fi
}
cleanup() {
  [ -f server.pid ] && kill -9 "$(cat server.pid)" 2>/dev/null
  kill $(jobs -p) 2>/dev/null
  true
}
trap cleanup EXIT

install_version 1
start_server
old=$!
until logged "v1: listening"; do
  kill -0 "$old" 2>/dev/null || { echo "v1 didn't start"; exit 1; }
  sleep 0.05
done

say "v1 is up. here come the orders"
./bin/load -for "$howlong" > report.txt &
load=$!
sleep 3

install_version 2
case $how in
restart)
  say "3 seconds in: stop v1, then start v2"
  kill "$old"
  wait "$old" 2>/dev/null
  say "v1 has gone. starting v2"
  start_server
  ;;
overlap)
  say "3 seconds in: start v2 next to v1"
  start_server
  new=$!
  until logged "v2: listening"; do
    kill -0 "$new" 2>/dev/null || break
    sleep 0.05
  done
  if logged "v2: listening"; then
    say "v2 is up. stopping v1"
    kill "$old"
  else
    say "v2 didn't start"
  fi
  ;;
signal)
  say "3 seconds in: deploy v2"
  kill -HUP "$old"
  ;;
broken)
  cp broken/config.json config.json
  say "3 seconds in: deploy v2 (there's a typo in its config.json)"
  kill -HUP "$old"
  ;;
twenty)
  for n in $(seq 2 21); do
    install_version "$n"
    kill -HUP "$(cat server.pid)"
    for _ in $(seq 200); do logged "v$n: listening" && break; sleep 0.05; done
    logged "v$n: listening" || { echo "v$n never came up"; break; }
    printf 'deploy %2d: v%-2d is up\n' $((n - 1)) "$n"
    sleep 1.3
  done
  ;;
esac

wait "$load"
sleep 0.5
cat report.txt
