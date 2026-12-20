package main

import (
	"fmt"
	"testing"
)

type Point struct{ X, Y int }

var made int // how many points were made, for a metrics page

func count() { made++ }

func NewPoint(x, y int) *Point {
	p := &Point{x, y}
	count() // no defer: nothing here can fail or return early
	return p
}

func main() {
	allocs := testing.AllocsPerRun(1000, func() {
		p := NewPoint(1, 2)
		_ = p.X + p.Y
	})
	fmt.Println("heap allocations per NewPoint:", allocs)
}
