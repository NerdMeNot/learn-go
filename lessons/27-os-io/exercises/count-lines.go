package lines

import "io"

// Count returns how many lines r holds. A last line without a "\n" still
// counts; an empty input has 0 lines. A line can be any length: a 1 MB line is
// one line. If reading fails, Count returns the error.
func Count(r io.Reader) (int, error) {
	panic(`TODO: bufio.NewReader(r), then ReadString('\n') in a loop; count a piece before you look at err`)
}
