#!/usr/bin/env bash
# in-runner-pg.sh DIR CMD...: like in-runner.sh, but PostgreSQL 17 with pgvector is running in the container and
# GOHELP_PG points at it (a Unix socket, so there is no password and no network). Still --network none.
# The image gohelp-pg:dev is the runner image plus Debian's postgresql and postgresql-17-pgvector, built once
# (WITH network) from scripts/pg.Dockerfile, the way guides/ai-rag installs them in its session.
set -euo pipefail
here="$(cd "$(dirname "$0")/.." && pwd)"
dir="$1"; shift
if ! docker image inspect gohelp-pg:dev >/dev/null 2>&1; then
  docker build -t gohelp-pg:dev -f "$here/scripts/pg.Dockerfile" "$here/scripts"
fi
mkdir -p "$here/.modcache"
exec docker run --rm -i --network none \
  -v "$here":/gohelp -v gohelp-gocache:/root/.cache/go-build -v "$here/.modcache":/root/go/pkg/mod \
  -e GOPROXY=off -e GOFLAGS=-mod=mod -w "/gohelp/$dir" --entrypoint sh gohelp-pg:dev -c '
set -e
pg_ctlcluster 17 main start
for i in $(seq 1 50); do runuser -u postgres -- pg_isready -q && break; sleep 0.2; done
runuser -u postgres -- createuser -s root 2>/dev/null || true
runuser -u postgres -- dropdb --if-exists --force root
runuser -u postgres -- createdb -O root root
export GOHELP_PG="postgres://root@/root?host=/var/run/postgresql"
exec "$@"
' sh "$@"
