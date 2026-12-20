package tags

// Unique returns the distinct values of tags, sorted. It must not change tags:
// the caller still uses it, in its original order.
func Unique(tags []string) []string {
	panic("TODO: slices.Clone first, then slices.Sort and slices.Compact the copy")
}
