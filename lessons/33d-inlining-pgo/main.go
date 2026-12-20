package main

import (
	"fmt"
	"testing"
)

type Point struct{ X, Y int }

// NewPoint is small, so the compiler copies its body into each caller: it inlines it.
func NewPoint(x, y int) *Point { return &Point{x, y} }

// NewPointCalled is the same function, with inlining switched off.
//
//go:noinline
func NewPointCalled(x, y int) *Point { return &Point{x, y} }

func main() {
	inlined := testing.AllocsPerRun(1000, func() {
		p := NewPoint(1, 2)
		_ = p.X + p.Y
	})
	called := testing.AllocsPerRun(1000, func() {
		p := NewPointCalled(1, 2)
		_ = p.X + p.Y
	})
	fmt.Println("heap allocations per call, inlined:    ", inlined)
	fmt.Println("heap allocations per call, not inlined:", called)
}
