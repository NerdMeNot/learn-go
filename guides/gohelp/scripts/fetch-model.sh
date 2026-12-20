#!/usr/bin/env bash
# fetch-model.sh: download all-MiniLM-L6-v2 (Apache-2.0, 90 MB) into .model/ at a pinned revision and check
# it against the SHA-256 sums the guides/ai-rag page uses. Runs curl inside the runner image (network on),
# so nothing but Docker touches the network. Only step 4 and 5's `-embedder minilm` need these files.
set -euo pipefail
here="$(cd "$(dirname "$0")/.." && pwd)"
mkdir -p "$here/.model"
exec docker run --rm --network bridge -v "$here/.model":/model -w /model --entrypoint sh learngo-runner:dev -c '
R=1110a243fdf4706b3f48f1d95db1a4f5529b4d41
for f in model.safetensors vocab.txt; do
  [ -s $f ] || curl -sSfL -o $f https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2/resolve/$R/$f
done
sha256sum -c <<SUMS
53aa51172d142c89d9012cce15ae4d6cc0ca6895895114379cacb4fab128d9db  model.safetensors
07eced375cec144d27c900241f3e339478dec958f92fddbc551f295c992038a3  vocab.txt
SUMS
'
