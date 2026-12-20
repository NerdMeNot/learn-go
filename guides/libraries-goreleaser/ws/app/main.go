package main

import (
	"fmt"
	"runtime"
)

// GoReleaser fills these in at build time (see ldflags in .goreleaser.yaml).
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	fmt.Printf("hello %s (commit %s, %s)\n", version, commit, date)
	fmt.Printf("running on %s/%s\n", runtime.GOOS, runtime.GOARCH)
}
