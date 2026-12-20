package main

import (
	"fmt"
	"unsafe"
)

func down(depth int) byte {
	var frame [100]byte
	if depth == 0 {
		return frame[0]
	}
	return down(depth-1) + frame[depth%100]
}

func main() {
	x := 42 // a local variable on main's stack
	before := uintptr(unsafe.Pointer(&x))
	down(10_000) // deep enough that the stack has to grow
	after := uintptr(unsafe.Pointer(&x))

	fmt.Println("x is still:", x)
	fmt.Println("x moved to a new address:", before != after)
}
