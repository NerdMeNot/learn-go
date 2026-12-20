package main

import (
	"fmt"
	"testing"
)

var on = false // debug logging is off

func debugf(format string, args ...any) {
	if !on {
		return
	}
	fmt.Printf(format, args...)
}

var id = 1000 // an order number

func main() {
	fmt.Println("call debugf:", testing.AllocsPerRun(100, func() {
		id++
		debugf("order %d\n", id)
	}))
	fmt.Println("check first:", testing.AllocsPerRun(100, func() {
		id++
		if on {
			debugf("order %d\n", id)
		}
	}))
}
