package main

import "fmt"

func Map[T, U any](xs []T, f func(T) U) []U { return nil }

func Convert[To, From ~int | ~float64](xs []From) []To { return nil }

func Pair[T any](a, b T) [2]T { return [2]T{a, b} }

func main() {
	fmt.Println(Convert([]int{1, 2})) // To appears only in the result
	fmt.Println(Map([]int{1}, nil))   // nil says nothing about U
	fmt.Println(Pair(1, "one"))       // one T cannot be both
	var n int = 2
	fmt.Println(Pair(n, 2.5)) // T is int from n; 2.5 is not an int
}
