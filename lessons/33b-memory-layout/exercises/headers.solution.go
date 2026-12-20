package headers

import "slices"

// Headers returns the first n bytes of each file (all of it, if a file is
// shorter). The files are large and the caller drops them afterwards, so each
// header must be a copy that doesn't keep its file's array alive.
func Headers(files [][]byte, n int) [][]byte {
	out := make([][]byte, 0, len(files))
	for _, f := range files {
		out = append(out, slices.Clone(f[:min(n, len(f))]))
	}
	return out
}
