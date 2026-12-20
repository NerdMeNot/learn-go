package main

import (
	"fmt"
	"iter"
	"slices"
)

// Zip pairs up two sequences and stops at the end of the shorter one.
// One side is ranged over; the other is pulled one value at a time.
func Zip[A, B any](as iter.Seq[A], bs iter.Seq[B]) iter.Seq2[A, B] {
	return func(yield func(A, B) bool) {
		next, stop := iter.Pull(bs)
		defer stop()
		for a := range as {
			b, ok := next()
			if !ok || !yield(a, b) {
				return
			}
		}
	}
}

func main() {
	names := slices.Values([]string{"ana", "bo", "cy"})
	scores := slices.Values([]int{90, 72})
	for name, score := range Zip(names, scores) {
		fmt.Println(name, score)
	}
}
