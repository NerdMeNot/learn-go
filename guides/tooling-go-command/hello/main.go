// Command hello greets, and reports how it was built.
package main

import (
	"fmt"
	"os"
	"runtime/debug"
	"strings"

	"example.com/hello/greet"
)

// version is "dev" unless the build sets it:
//
//	go build -ldflags "-X main.version=1.4.0"
var version = "dev"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "version":
			printVersion()
			return
		case "crash":
			panic("crash requested")
		}
	}
	fmt.Printf("%s (%s edition, built for %s)\n", greet.Hello("gopher"), edition, platform)
}

// printVersion prints the -X value, then what the go command recorded in the binary.
func printVersion() {
	fmt.Println("version:", version)
	info, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("no build info")
		return
	}
	fmt.Println("go:", info.GoVersion)
	fmt.Println("module:", info.Main.Path, info.Main.Version)
	for _, s := range info.Settings {
		if strings.HasPrefix(s.Key, "vcs") {
			fmt.Printf("%s: %s\n", s.Key, s.Value)
		}
	}
}
