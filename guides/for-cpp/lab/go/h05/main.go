package main

import "fmt"

// The same habit in Go: assigning a slice copies its header (pointer, length,
// capacity), not the elements. a and b share one array.
func main() {
	a := []int{1, 2, 3}
	b := a
	b[0] = 99
	fmt.Println("a[0] =", a[0], ", b[0] =", b[0])
}
