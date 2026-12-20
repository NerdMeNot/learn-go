package main

import (
	"os"
	"runtime/pprof"
)

func main() {
	// The profile is called "goroutine". Lookup returns nil for a name it doesn't know.
	pprof.Lookup("goroutines").WriteTo(os.Stdout, 1)
}
