package main

import (
	"fmt"
	"sync/atomic"
)

const (
	started uint32 = 1 << iota
	draining
	stopped
)

func main() {
	var state atomic.Uint32
	old := state.Or(started) // set a bit; Or returns the value before
	fmt.Printf("before Or: %03b, after: %03b\n", old, state.Load())
	state.Or(draining)
	old = state.And(^started) // clear a bit
	fmt.Printf("before And: %03b, after: %03b\n", old, state.Load())
	fmt.Println("draining:", state.Load()&draining != 0, "stopped:", state.Load()&stopped != 0)
}
