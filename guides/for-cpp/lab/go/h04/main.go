package main

import "fmt"

// The same habit in Go: a pointer to an element, then append. Nothing crashes:
// the pointer keeps the old array alive. But append moved the slice to a new
// array, so the write through the pointer no longer shows in the slice.
func main() {
	v := []int{1, 2, 3}
	first := &v[0]
	v = append(v, 4) // capacity was 3: a new array
	*first = 100
	fmt.Println("v[0] =", v[0], " *first =", *first)
}
