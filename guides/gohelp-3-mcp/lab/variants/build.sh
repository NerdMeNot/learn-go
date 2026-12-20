#!/bin/sh
# build.sh OUT [GODOC_FILE] [MAIN_FILE]: build godoc-mcp as /usr/local/bin/OUT from a COPY of gohelp,
# with internal/godoc/godoc.go and/or cmd/godoc-mcp/main.go swapped for the given files ("-" keeps the original).
# The module in gohelp/ is never touched.
set -e
out=$1; g=${2:--}; m=${3:--}
rm -rf ".v-$out"; cp -R gohelp ".v-$out"
[ "$g" != "-" ] && cp "$g" ".v-$out/internal/godoc/godoc.go"
[ "$m" != "-" ] && cp "$m" ".v-$out/cmd/godoc-mcp/main.go"
(cd ".v-$out" && go build -o "/usr/local/bin/$out" ./cmd/godoc-mcp)
