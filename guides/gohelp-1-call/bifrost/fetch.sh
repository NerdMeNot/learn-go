#!/usr/bin/env bash
# fetch.sh: the one step of the Bifrost runs that uses the network. Run it once; every run after it is `--network none`.
#
#   guides/gohelp-1-call/bifrost/fetch.sh
#
# It puts four things in guides/.bifrost/ (git-ignored, deliberately outside the guide folder: the extract embeds
# every file in a guide folder, and the binary is 160 MB):
#   bifrost-http         the gateway, taken out of the official image maximhq/bifrost:v2.9.1 (linux/arm64, a static Go binary)
#   modcache/            the Go modules for the library demo (github.com/maximhq/bifrost/core v1.20.0), via `go mod tidy`
#   datasheet/           pricing.json and model-parameters.json from getbifrost.ai: Bifrost v2.9.1 refuses to start without them
#                        (it fetches them at startup), so an offline run points `framework.pricing` at these files
#   FETCHED.txt          what was fetched: image digest, sha256 of the binary, module versions
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
out="$here/../../.bifrost"
version=v2.9.1
core=v1.20.0
mkdir -p "$out/modcache"

docker pull --platform linux/arm64 "maximhq/bifrost:$version" >/dev/null
digest="$(docker image inspect "maximhq/bifrost:$version" --format '{{index .RepoDigests 0}}')"
id="$(docker create --platform linux/arm64 "maximhq/bifrost:$version")"
trap 'docker rm "$id" >/dev/null' EXIT
docker cp "$id:/app/main" "$out/bifrost-http"
sum="$(shasum -a 256 "$out/bifrost-http" | cut -d' ' -f1)"

# The library: go.mod and go.sum come from the demo's own folder; the download is the only networked step.
docker run --rm --network bridge --platform linux/arm64 \
  -v "$here/lib":/lib -v "$out/modcache":/root/go/pkg/mod \
  -e GOFLAGS=-mod=mod -w /lib --entrypoint go learngo-runner:dev mod tidy

mkdir -p "$out/datasheet"
curl -sfL -o "$out/datasheet/pricing.json" https://getbifrost.ai/datasheet
curl -sfL -o "$out/datasheet/model-parameters.json" https://getbifrost.ai/datasheet/model-parameters

{
  echo "gateway: transports/$version, image $digest"
  echo "gateway binary sha256: $sum"
  echo "library: github.com/maximhq/bifrost/core $core"
  echo "datasheet pricing.json sha256: $(shasum -a 256 "$out/datasheet/pricing.json" | cut -d' ' -f1)"
  echo "datasheet model-parameters.json sha256: $(shasum -a 256 "$out/datasheet/model-parameters.json" | cut -d' ' -f1)"
  echo "fetched: $(date -u +%Y-%m-%dT%H:%MZ)"
} > "$out/FETCHED.txt"
cat "$out/FETCHED.txt"
