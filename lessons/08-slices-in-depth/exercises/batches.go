package slicing

// Batches splits items into batches of at most size items, in order. The last
// batch may be shorter. Each batch is a view of items (no copying), but a
// caller that appends to one batch must not overwrite the next.
func Batches(items []string, size int) [][]string {
	panic("TODO: step i by size; take items[i:end:end] so each batch's capacity stops at its end")
}
