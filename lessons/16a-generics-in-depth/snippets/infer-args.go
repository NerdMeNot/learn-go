package main

import (
	"fmt"
	"strconv"
)

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func Double[T ~int | ~float64](x T) T { return x * 2 }

// Convert lists To first, so a call can give To and let Go infer From.
func Convert[To, From ~int | ~float64](xs []From) []To {
	out := make([]To, len(xs))
	for i, x := range xs {
		out[i] = To(x)
	}
	return out
}

func main() {
	// T from []int; U from strconv.Itoa's result.
	fmt.Printf("%q\n", Map([]int{1, 2}, strconv.Itoa))
	// Double is generic itself: its T is inferred from Map's T (float64).
	fmt.Println(Map([]float64{1.5, 2}, Double))
	// A partial list: To is given, From is inferred from the argument.
	fmt.Println(Convert[float64]([]int{1, 2}))
	// Untyped constants of different kinds: the "larger" kind wins.
	fmt.Printf("%v %T\n", max(1, 2.5), max(1, 2.5))
}
