package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

func main() {
	defaults := "(none)"
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "DefaultGODEBUG" {
				defaults = s.Value
			}
		}
	}
	fmt.Println("GODEBUG defaults baked in:", defaults)
	fmt.Println("GOMAXPROCS:", runtime.GOMAXPROCS(0))
}
