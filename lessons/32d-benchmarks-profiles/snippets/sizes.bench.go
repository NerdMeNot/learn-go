package sizes

import "slices"

// InSlice looks x up by scanning a slice.
func InSlice(s []int, x int) bool { return slices.Contains(s, x) }

// InMap looks x up in a map.
func InMap(m map[int]bool, x int) bool { return m[x] }
