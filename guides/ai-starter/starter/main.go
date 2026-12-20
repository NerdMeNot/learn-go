// Command tally prints the number of lines, words and bytes in the files it
// is given, or in standard input when it is given none.
package main

import (
	"fmt"
	"io"
	"os"

	"example.com/tally/internal/count"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "tally:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	var (
		stats count.Stats
		err   error
	)
	if len(args) == 0 {
		stats, err = count.Reader(stdin)
	} else {
		stats, err = count.Files(args)
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "%d lines  %d words  %d bytes\n", stats.Lines, stats.Words, stats.Bytes)
	return err
}
