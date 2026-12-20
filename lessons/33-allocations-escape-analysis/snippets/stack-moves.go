package main

import (
	"fmt"
	"unsafe"
)

// deep calls itself n times, so the goroutine's stack must grow.
func deep(n int) int {
	var pad [64]byte // make each frame bigger
	if n == 0 {
		return int(pad[0])
	}
	return deep(n-1) + int(pad[1])
}

func main() {
	x := 42
	p := &x // x does not escape: it lives on main's stack
	before := uintptr(unsafe.Pointer(p))
	deep(10_000) // about 1 MB of frames: the runtime copies the stack somewhere bigger
	after := uintptr(unsafe.Pointer(p))
	fmt.Println("x's address changed:", before != after)
	fmt.Println("*p is still:", *p)
}
