package headers

// Headers returns the first n bytes of each file (all of it, if a file is
// shorter). The files are large and the caller drops them afterwards, so each
// header must be a copy that doesn't keep its file's array alive.
func Headers(files [][]byte, n int) [][]byte {
	panic("TODO: take min(n, len(f)) bytes of each file and slices.Clone them")
}
