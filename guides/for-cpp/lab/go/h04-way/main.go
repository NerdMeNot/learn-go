package main

import "fmt"

// The Go way: keep the index, not a pointer, while the slice can grow.
func main() {
	v := []int{1, 2, 3}
	first := 0
	v = append(v, 4)
	v[first] = 100
	fmt.Println("v[0] =", v[0])
}
