package grep

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// Grep writes to w each line of r that contains word, as "<line number>: <line>\n"
// (numbers start at 1), and returns how many lines matched. Errors from
// reading r or from writing to w are returned.
func Grep(w io.Writer, r io.Reader, word string) (int, error) {
	sc := bufio.NewScanner(r)
	matches := 0
	for n := 1; sc.Scan(); n++ {
		if !strings.Contains(sc.Text(), word) {
			continue
		}
		if _, err := fmt.Fprintf(w, "%d: %s\n", n, sc.Text()); err != nil {
			return matches, err
		}
		matches++
	}
	return matches, sc.Err()
}
