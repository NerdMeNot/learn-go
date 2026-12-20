package main

import (
	"fmt"
	"slices"
)

type Point struct{ X, Y int }

// The Go way: clone when you want a copy. Structs and arrays, unlike slices,
// are values: assigning them copies, as in C++.
func main() {
	a := []int{1, 2, 3}
	b := slices.Clone(a)
	b[0] = 99
	fmt.Println("slice: a[0] =", a[0], ", b[0] =", b[0])

	p := Point{1, 2}
	q := p
	q.X = 99
	fmt.Println("struct: p.X =", p.X, ", q.X =", q.X)

	arr := [3]int{1, 2, 3}
	arr2 := arr
	arr2[0] = 99
	fmt.Println("array: arr[0] =", arr[0], ", arr2[0] =", arr2[0])
}
