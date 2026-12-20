package main

import (
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run greets: "greet -name Ada" prints "hello, Ada" and returns 0; "-shout" prints it in
// capitals. With no -name, or a flag it does not know, it writes an error to stderr and
// returns 2.
func run(args []string, stdout, stderr io.Writer) int {
	panic("TODO: a flag.NewFlagSet with ContinueOnError and SetOutput(stderr)")
}
