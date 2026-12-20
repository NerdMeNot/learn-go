package tally

import (
	"bufio"
	"fmt"
	"io"
)

// Tally counts the lines of r and writes a one-line report to w. It takes interfaces, so a
// test can pass a string, a buffer, or a reader that fails, instead of real files.
func Tally(r io.Reader, w io.Writer) error {
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("tally: %w", err)
	}
	_, err := fmt.Fprintf(w, "%d lines\n", n)
	return err
}
