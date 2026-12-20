package main

import (
	"fmt"
	"sync/atomic"
)

// A lock-free stack whose nodes live in an array and are linked by index. Popped
// slots go on a free list and are reused, the way C code and object pools reuse memory.
type node struct {
	value string
	next  int32 // -1: the end
}

var (
	slots [8]node
	free  []int32 // slots ready for reuse
	top   atomic.Int32
)

func push(v string) {
	i := free[len(free)-1]
	free = free[:len(free)-1]
	for {
		old := top.Load()
		slots[i] = node{v, old}
		if top.CompareAndSwap(old, i) {
			return
		}
	}
}

// pop, in two halves, so that another goroutine's work can be put between them.
func popStart() (old, next int32) {
	old = top.Load()
	return old, slots[old].next
}

func popFinish(old, next int32) bool {
	if !top.CompareAndSwap(old, next) {
		return false
	}
	free = append(free, old)
	return true
}

func pop() string {
	for {
		old, next := popStart()
		if popFinish(old, next) {
			return slots[old].value
		}
	}
}

func contents() []string {
	var out []string
	for i := top.Load(); i != -1; i = slots[i].next {
		out = append(out, slots[i].value)
	}
	return out
}

func main() {
	top.Store(-1)
	free = []int32{7, 6, 5, 4, 3, 2, 1, 0}
	push("C")
	push("B")
	push("A")
	fmt.Println("stack:", contents())

	// Goroutine 1 starts a pop: it reads top (A, in slot 2) and A's next (B, slot 1)...
	old, next := popStart()

	// ...and before its compare-and-swap, goroutine 2 pops A and pushes D.
	// D gets the slot A had, slot 2: the free list hands back the last slot freed.
	pop()
	push("D")
	fmt.Println("goroutine 2 left:", contents())

	// Goroutine 1 goes on. top is slot 2 again, so its compare-and-swap succeeds.
	fmt.Println("goroutine 1's swap succeeded:", popFinish(old, next))
	fmt.Println("goroutine 1 thinks it popped A; the slot holds:", slots[old].value)
	fmt.Println("stack:", contents(), "(D was never popped, and it is gone)")
}
