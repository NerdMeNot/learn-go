package setup

import (
	"math/rand/v2"
	"slices"
)

// Table builds a sorted table of n random numbers: the slow setup.
func Table(n int) []int {
	r := rand.New(rand.NewPCG(1, 2))
	t := make([]int, n)
	for i := range t {
		t[i] = r.IntN(1 << 30)
	}
	slices.Sort(t)
	return t
}

// Has reports whether x is in the sorted table: the work to measure.
func Has(table []int, x int) bool {
	_, found := slices.BinarySearch(table, x)
	return found
}
