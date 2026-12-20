package main

import (
	"fmt"
	"sync/atomic"
)

// The same lock-free stack, with pointers and the garbage collector instead of slots.
type node struct {
	value string
	next  *node
}

var top atomic.Pointer[node]

func push(v string) {
	n := &node{value: v} // always a new node: memory is never reused while anyone can see it
	for {
		n.next = top.Load()
		if top.CompareAndSwap(n.next, n) {
			return
		}
	}
}

func popStart() (old, next *node) {
	old = top.Load()
	return old, old.next
}

func popFinish(old, next *node) bool {
	return top.CompareAndSwap(old, next)
}

func pop() string {
	for {
		old, next := popStart()
		if popFinish(old, next) {
			return old.value
		}
	}
}

func contents() []string {
	var out []string
	for n := top.Load(); n != nil; n = n.next {
		out = append(out, n.value)
	}
	return out
}

func main() {
	push("C")
	push("B")
	push("A")
	fmt.Println("stack:", contents())

	old, next := popStart() // goroutine 1 reads A and A's next, B
	pop()                   // goroutine 2 pops A and pushes D
	push("D")
	fmt.Println("goroutine 2 left:", contents())

	// goroutine 1 still holds A, so D cannot be at A's address: the swap fails.
	fmt.Println("goroutine 1's swap succeeded:", popFinish(old, next))
	fmt.Println("goroutine 1 retries and pops:", pop())
	fmt.Println("stack:", contents())
}
