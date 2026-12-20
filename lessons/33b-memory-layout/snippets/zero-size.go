package main

import (
	"fmt"
	"unsafe"
)

// A set: the values take no space.
type Set map[string]struct{}

// A zero-size field last still costs space: a pointer to it must not point
// past the end of the struct, into whatever comes next in memory.
type Last struct {
	N    int64
	Done struct{}
}

type First struct {
	Done struct{}
	N    int64
}

func main() {
	seen := Set{}
	seen["go"] = struct{}{}
	_, ok := seen["go"]
	fmt.Println("in the set:", ok)
	fmt.Println("struct{}:  ", unsafe.Sizeof(struct{}{}), " [0]int:", unsafe.Sizeof([0]int{}), " [1000]struct{}:", unsafe.Sizeof([1000]struct{}{}))
	fmt.Println("Last:      ", unsafe.Sizeof(Last{}), " First:", unsafe.Sizeof(First{}))
	done := make(chan struct{}) // a signal, with no data to copy
	close(done)
	<-done
	fmt.Println("closed channel received from")
}
