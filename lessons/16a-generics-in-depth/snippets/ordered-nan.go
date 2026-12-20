package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// Largest uses >, which cmp.Ordered allows for every float, NaN included.
func Largest[T cmp.Ordered](xs []T) T {
	best := xs[0]
	for _, x := range xs[1:] {
		if x > best {
			best = x
		}
	}
	return best
}

func main() {
	nan := math.NaN()
	a := []float64{nan, 1, 2}
	b := []float64{1, nan, 2}

	fmt.Println("Largest(a), Largest(b):", Largest(a), Largest(b))
	fmt.Println("slices.Max(a), (b):    ", slices.Max(a), slices.Max(b))
	fmt.Println("NaN > 1, NaN < 1:      ", nan > 1, nan < 1)
	fmt.Println("cmp.Compare(NaN, 1):   ", cmp.Compare(nan, 1))
	slices.Sort(b)
	fmt.Println("slices.Sort(b):        ", b)
}
