package tags

import "slices"

// Unique returns the distinct values of tags, sorted. It must not change tags:
// the caller still uses it, in its original order.
func Unique(tags []string) []string {
	out := slices.Clone(tags)
	slices.Sort(out)
	return slices.Compact(out)
}
