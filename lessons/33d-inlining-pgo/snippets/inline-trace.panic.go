package main

import "fmt"

// first is small enough to be inlined into main.
func first(xs []string) string { return xs[0] }

func main() {
	fmt.Println(first([]string{"a", "b"}))
	fmt.Println(first(nil)) // index out of range, inside the inlined copy
}
