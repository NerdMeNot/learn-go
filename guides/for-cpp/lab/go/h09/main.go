package main

import "fmt"

type Point struct{ X, Y int }

// The same code in Go is correct. The compiler sees that p outlives the call
// (escape analysis) and puts it on the heap; the garbage collector frees it
// when nothing points to it any more. There is no delete.
func makePoint(x, y int) *Point {
	p := Point{x, y}
	return &p
}

func main() {
	p := makePoint(1, 2)
	fmt.Println(p.X, p.Y)
}
