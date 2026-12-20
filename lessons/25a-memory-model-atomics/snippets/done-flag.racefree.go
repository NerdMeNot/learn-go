package main

import (
	"fmt"
	"sync/atomic"
)

var message string // a plain string: the atomic flag publishes it
var done atomic.Bool

func setup() {
	message = "hello, world"
	done.Store(true)
}

func main() {
	go setup()
	for !done.Load() {
	}
	fmt.Println(message)
}
