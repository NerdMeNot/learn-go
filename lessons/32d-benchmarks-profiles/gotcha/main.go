package main

import (
	"fmt"
	"testing"
)

type Point struct{ X, Y int }

// NewPoint returns a pointer to a new Point: one allocation per call, it seems.
func NewPoint(x, y int) *Point { return &Point{x, y} }

var points []*Point

func main() {
	// The benchmark calls NewPoint and throws the result away.
	bench := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			NewPoint(1, 2)
		}
	})
	fmt.Println("benchmark: allocations per NewPoint:", bench.AllocsPerOp())

	// The program keeps what NewPoint returns.
	points = make([]*Point, 0, 1000)
	real := testing.AllocsPerRun(1000, func() {
		points = append(points, NewPoint(1, 2))
	})
	fmt.Println("program:   allocations per NewPoint:", real)
}
