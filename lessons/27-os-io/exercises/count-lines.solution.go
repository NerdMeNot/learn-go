package lines

import (
	"bufio"
	"io"
)

// Count returns how many lines r holds. A last line without a "\n" still
// counts; an empty input has 0 lines. A line can be any length: a 1 MB line is
// one line. If reading fails, Count returns the error.
func Count(r io.Reader) (int, error) {
	br := bufio.NewReader(r)
	lines := 0
	for {
		line, err := br.ReadString('\n')
		if line != "" {
			lines++ // count the piece first: the last one arrives with io.EOF
		}
		if err == io.EOF {
			return lines, nil
		}
		if err != nil {
			return 0, err
		}
	}
}
