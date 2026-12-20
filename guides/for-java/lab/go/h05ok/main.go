// The Go way: a type parameter instead of a wildcard.
package main

import "fmt"

func printAll[T any](xs []T) {
	for _, x := range xs {
		fmt.Print(x, " ")
	}
	fmt.Println()
}

type Number interface {
	~int | ~int64 | ~float64
}

func sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	names := []string{"ana", "bo"}
	printAll(names)
	fmt.Println(sum([]int{1, 2, 3}), sum([]float64{0.5, 0.25}))
}
