#!/usr/bin/env bash
# fetch-modules.sh: fill .modcache/ with the modules step 4 and 5 need (pgx for PostgreSQL, x/text for the
# MiniLM tokenizer), by running `go mod download` in the runner image WITH network. Everything after this,
# build, vet, test, runs with --network none against that cache (GOPROXY=off). Run it once.
set -euo pipefail
here="$(cd "$(dirname "$0")/.." && pwd)"
mkdir -p "$here/.modcache"
for step in step4 step5; do
  [ -d "$here/$step" ] || continue
  docker run --rm --network bridge -v "$here":/gohelp -v "$here/.modcache":/root/go/pkg/mod \
    -e GOFLAGS=-mod=mod -w "/gohelp/$step" --entrypoint go learngo-runner:dev mod download
done
