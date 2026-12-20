#!/bin/sh
# Runs the HIDDEN acceptance checks (zz_hidden_test.go) against project folders, in the runner image
# (learngo-runner:dev, Go 1.27.4), with no network, in the same spirit as guides/mentor-test/run-checks.sh.
#
#   sh guides/articles-ai-rate-limiter/checks/run-checks.sh [PROJECT_DIR ...]
#
# With no arguments it checks every ../transcripts/*.files folder (what the assistant left behind).
# Each project is copied inside a throwaway container, the hidden test is added, and:
#   go vet, the project's own tests (-race), then each hidden check in its own process (-race), so a
#   crash in one check does not hide the others.
# Output: $RESULTS_DIR/<id>.txt (raw), then summarize.py writes <id>.json and summary.md.
# RESULTS_DIR defaults to checks/results. Set JOBS to run several projects at once (default 3).
set -eu

here=$(cd "$(dirname "$0")" && pwd)
image=${RUNNER_IMAGE:-learngo-runner:dev}
results=${RESULTS_DIR:-$here/results}
jobs=${JOBS:-3}
mkdir -p "$results"

if [ $# -eq 0 ]; then
  set -- "$here"/../transcripts/*.files
fi

run_one() {
  proj=$(cd "$1" && pwd)
  id=$(basename "$proj" .files)
  docker run --rm --network none --memory 3g --cpus 2 --entrypoint sh \
    -v "$proj":/proj:ro -v "$here":/checks:ro "$image" -c '
set -u
rm -rf /tmp/w; mkdir -p /tmp/w; cp -r /proj/. /tmp/w/; cp /checks/zz_hidden_test.go /tmp/w/; cd /tmp/w
echo "== go version"; go version
echo "== go vet"; go vet ./... 2>&1; echo "[exit $?]"
echo "== own tests (-race)"; go test -race -count=1 -skip "^TestHC" ./... 2>&1; echo "[exit $?]"
echo "== build hidden checks"
if go test -race -c -o /tmp/hc.test . 2>&1; then
  echo "[build ok]"
  for n in 01 02 03 04 05 06 07 09 10 11 12; do
    echo "== check $n"
    timeout 600 /tmp/hc.test -test.run "^TestHC${n}_" -test.v -test.timeout 590s 2>&1 | head -c 20000; echo "[exit $?]"
  done
else
  echo "[build failed]"
fi
' > "$results/$id.txt" 2>&1 || true
  echo "checked $id"
}

n=0
for p in "$@"; do
  run_one "$p" &
  n=$((n+1))
  if [ $((n % jobs)) -eq 0 ]; then wait; fi
done
wait
python3 "$here/summarize.py" "$results"
