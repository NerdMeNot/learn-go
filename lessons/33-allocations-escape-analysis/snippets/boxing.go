package main

import (
	"fmt"
	"testing"
)

var sink any // an interface that outlives each call

// Package-level variables: the compiler can't know their values.
var (
	small, large = 7, 1000
	word, empty  = "hello", ""
	point        = struct{ X, Y int }{1, 2}
	ptr          = &point
)

func main() {
	fmt.Println("allocations to put a value in an any:")
	fmt.Println("  int 7:        ", testing.AllocsPerRun(100, func() { sink = small }))
	fmt.Println("  int 1000:     ", testing.AllocsPerRun(100, func() { sink = large }))
	fmt.Println("  constant 1000:", testing.AllocsPerRun(100, func() { sink = 1000 }))
	fmt.Println("  string:       ", testing.AllocsPerRun(100, func() { sink = word }))
	fmt.Println("  empty string: ", testing.AllocsPerRun(100, func() { sink = empty }))
	fmt.Println("  struct value: ", testing.AllocsPerRun(100, func() { sink = point }))
	fmt.Println("  pointer:      ", testing.AllocsPerRun(100, func() { sink = ptr }))
	fmt.Println("  struct{}{}:   ", testing.AllocsPerRun(100, func() { sink = struct{}{} }))
}
