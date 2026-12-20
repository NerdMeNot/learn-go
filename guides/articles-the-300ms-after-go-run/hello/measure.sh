#!/usr/bin/env bash
# Times `go run main.go` in three situations, and the steps inside the middle one.
# Every number is the median of many runs, because a single timing is mostly luck.
set -e
runs=25 cold_runs=7
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
cp main.go hello.py "$work"; cd "$work"

micros() { echo "${EPOCHREALTIME/./}"; }
timed() { # file command... : appends how many microseconds the command took
  local file=$1 t0; shift; t0=$(micros)
  "$@" > /dev/null
  echo $(( $(micros) - t0 )) >> "$file"
}
median() { sort -n "$1" | awk '{ v[NR] = $1 } END { printf "%d", v[int((NR + 1) / 2)] / 1000 + 0.5 }'; }

go build -o hello main.go
for i in $(seq $runs); do
  # Change the comment, so go has never seen this file and has to do the work.
  sed -i -E "s|// .*|// round $i|" main.go

  # Ask go for its recipe, put a stopwatch around three of the lines, and follow it.
  go run -n main.go 2> recipe.sh
  sed -i -E \
    -e '/\/compile -o/{s|^|t=$(micros); |;s|$|; echo $(( $(micros) - t )) >> compile|}' \
    -e '/\/link -o/{s|^|t=$(micros); |;s|$|; echo $(( $(micros) - t )) >> link|}' \
    -e "s|^\\\$WORK/b001/exe/main\$|timed '$work/run' \$WORK/b001/exe/main|" recipe.sh
  mkdir scratch
  ( export WORK=$work/scratch; source ./recipe.sh )
  rm -r scratch

  timed edited    go run main.go
  timed unchanged go run main.go
  timed python    python3 hello.py
  timed built     ./hello
done
for i in $(seq $cold_runs); do
  mkdir empty
  GOCACHE=$work/empty timed cold go run main.go
  rm -r empty
done

edited=$(median edited) compile=$(median compile) link=$(median link) run=$(median run)
row() { printf '%-28s %5s ms\n' "$1" "$2"; }
echo "medians of $runs runs ($cold_runs for the empty cache)"
echo
row "go run, empty cache"         "$(median cold)"
row "go run, right after an edit" "$edited"
row "    compiling main.go"       "$compile"
row "    linking"                 "$link"
row "    running hello"           "$run"
row "    go itself (the rest)"    "$(( edited - compile - link - run ))"
row "go run, nothing changed"     "$(median unchanged)"
echo
row "python3 hello.py"            "$(median python)"
row "./hello, already built"      "$(median built)"
