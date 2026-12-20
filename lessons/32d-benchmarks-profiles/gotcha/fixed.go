package main

import (
	"fmt"
	"testing"
)

type Point struct{ X, Y int }

// NewPoint returns a pointer to a new Point.
func NewPoint(x, y int) *Point { return &Point{x, y} }

var points []*Point

// sink is where the benchmark keeps each result, as the program does.
var sink *Point

func main() {
	bench := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			sink = NewPoint(1, 2)
		}
	})
	fmt.Println("benchmark: allocations per NewPoint:", bench.AllocsPerOp())

	points = make([]*Point, 0, 1000)
	real := testing.AllocsPerRun(1000, func() {
		points = append(points, NewPoint(1, 2))
	})
	fmt.Println("program:   allocations per NewPoint:", real)
}
