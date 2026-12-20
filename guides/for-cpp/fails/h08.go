package main

import "fmt"

// The same habit in Go: a type parameter that allows any type, used with >.
func MaxOf[T any](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func main() {
	fmt.Println(MaxOf(3, 7))
	fmt.Println(MaxOf("pear", "apple"))
}
