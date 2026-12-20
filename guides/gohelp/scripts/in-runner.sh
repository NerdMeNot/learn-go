#!/usr/bin/env bash
# in-runner.sh DIR CMD...: run a command inside the runner image, in guides/gohelp/DIR, with no network.
#   scripts/in-runner.sh step1 go test -race ./...
# The Go build cache lives in a Docker volume so repeat runs are fast; modules (step 4 and 5 only) come from
# the read-only module cache in .modcache/ (see scripts/fetch-modules.sh); GOFLAGS=-mod=mod and GOPROXY=off keep it honest.
set -euo pipefail
here="$(cd "$(dirname "$0")/.." && pwd)"
dir="$1"; shift
net="${NETWORK:-none}"
mkdir -p "$here/.modcache"
exec docker run --rm -i --network "$net" \
  -v "$here":/gohelp \
  -v gohelp-gocache:/root/.cache/go-build \
  -v "$here/.modcache":/root/go/pkg/mod \
  -e GOPROXY="${GOPROXY_IN:-off}" -e GOFLAGS="${GOFLAGS_IN:--mod=mod}" \
  -e CGO_ENABLED=1 \
  -w "/gohelp/$dir" --entrypoint "${1}" learngo-runner:dev "${@:2}"
