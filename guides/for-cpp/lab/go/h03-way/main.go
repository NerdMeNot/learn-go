package main

import "fmt"

// The Go way: check the length first, or range over the slice so the index
// can never be out of bounds.
func main() {
	v := []int{10, 20, 30}
	i := 3
	if i < len(v) {
		fmt.Println("v[3] =", v[i])
	} else {
		fmt.Println("no element", i, "in a slice of length", len(v))
	}
	for i, x := range v {
		fmt.Println(i, x)
	}
}
