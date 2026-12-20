package grep

import "io"

// Grep writes to w each line of r that contains word, as "<line number>: <line>\n"
// (numbers start at 1), and returns how many lines matched. Errors from
// reading r or from writing to w are returned.
func Grep(w io.Writer, r io.Reader, word string) (int, error) {
	panic("TODO: bufio.NewScanner(r); for each line that strings.Contains word, fmt.Fprintf(w, ...) and check its error; then return sc.Err()")
}
