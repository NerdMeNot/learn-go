// Command greet prints a greeting at a level of enthusiasm.
package main

import (
	"flag"
	"fmt"
	"os"
)

// version is set at build time: go build -ldflags "-X main.version=v1.2.3".
var version = "dev"

func main() {
	level := flag.String("level", "calm", "calm, warm or loud")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println("greet", version)
		return
	}
	l, err := ParseLevel(*level)
	if err != nil {
		fmt.Fprintln(os.Stderr, "greet:", err)
		os.Exit(2)
	}
	name := "world"
	if flag.NArg() > 0 {
		name = flag.Arg(0)
	}
	fmt.Println(Greet(name, l))
}
