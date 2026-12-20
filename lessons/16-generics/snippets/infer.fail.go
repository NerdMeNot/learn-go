package main

import "fmt"

// Zero returns the zero value of T. Nothing in the arguments says what T is.
func Zero[T any]() T {
	var z T
	return z
}

func main() {
	fmt.Println(Zero[int]()) // fine: T written out
	fmt.Println(Zero())      // T cannot be inferred
}
