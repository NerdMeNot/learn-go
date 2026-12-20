// Command days counts the days in a weather log, one day per line.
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

// run is the whole program: arguments in, text out, an exit code back.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("days", flag.ContinueOnError)
	fs.SetOutput(stderr)
	city := fs.String("city", "home", "which city the log is for")
	if err := fs.Parse(args); err != nil {
		return 2 // the flag package has already said what is wrong
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: days [-city name] file")
		return 2
	}
	log, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, "days:", err)
		return 1
	}
	fmt.Fprintf(stdout, "%s: %d days\n", *city, strings.Count(string(log), "\n"))
	return 0
}
