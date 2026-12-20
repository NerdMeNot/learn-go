package main

import "fmt"

// Map has two type parameters: the type it reads and the type it makes.
func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func main() {
	lengths := Map([]string{"go", "rust", "c"}, func(s string) int { return len(s) })
	fmt.Println("inferred:", lengths)

	halves := Map[int, float64]([]int{1, 2, 3}, func(n int) float64 { return float64(n) / 2 })
	fmt.Println("written out:", halves)
}
