package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run greets: "greet -name Ada" prints "hello, Ada" and returns 0; "-shout" prints it in
// capitals. With no -name, or a flag it does not know, it writes an error to stderr and
// returns 2.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("greet", flag.ContinueOnError)
	fs.SetOutput(stderr)
	name := fs.String("name", "", "who to greet")
	shout := fs.Bool("shout", false, "greet in capitals")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *name == "" {
		fmt.Fprintln(stderr, "greet: -name is required")
		return 2
	}
	msg := "hello, " + *name
	if *shout {
		msg = strings.ToUpper(msg)
	}
	fmt.Fprintln(stdout, msg)
	return 0
}
