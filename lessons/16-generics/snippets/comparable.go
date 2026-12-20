package main

import "fmt"

// Index says where want first appears, or -1 if it doesn't.
func Index[T comparable](xs []T, want T) int {
	for i, x := range xs {
		if x == want {
			return i
		}
	}
	return -1
}

func main() {
	fmt.Println(Index([]string{"ana", "bo"}, "bo"))
	fmt.Println(Index([]int{30, 90, 40}, 7))
}
