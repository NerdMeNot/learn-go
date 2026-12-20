package slicing

// Batches splits items into batches of at most size items, in order. The last
// batch may be shorter. Each batch is a view of items (no copying), but a
// caller that appends to one batch must not overwrite the next.
func Batches(items []string, size int) [][]string {
	var out [][]string
	for i := 0; i < len(items); i += size {
		end := min(i+size, len(items))
		out = append(out, items[i:end:end])
	}
	return out
}
