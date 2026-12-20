package main

import (
	"fmt"
	"testing"
)

type Point struct{ X, Y int }

// NewPoint returns a pointer. Whether the Point goes on the heap is the
// compiler's decision, made at each place NewPoint is called.
func NewPoint(x, y int) *Point { return &Point{x, y} }

var kept []*Point // outlives every call
var boxed any     // so does whatever is stored in it

func main() {
	n := 7
	used := testing.AllocsPerRun(1000, func() {
		p := NewPoint(n, n) // used here and dropped
		n = p.X + p.Y - n
	})
	stored := testing.AllocsPerRun(1000, func() {
		kept = append(kept[:0], NewPoint(n, n)) // kept after the call
	})
	inAny := testing.AllocsPerRun(1000, func() {
		boxed = Point{n, n} // a plain value, put in an interface
	})
	fmt.Println("heap allocations per call:")
	fmt.Println("  pointer used and dropped:", used)
	fmt.Println("  pointer stored in a slice:", stored)
	fmt.Println("  value stored in an any:   ", inAny)
}
