package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"time"
)

type Node struct {
	next *Node
	data [64]byte
}

func settle() { // a few collections, with time for cleanups and finalizers to run
	for range 5 {
		runtime.GC()
		time.Sleep(10 * time.Millisecond)
	}
}

var saved *Node

func main() {
	var finalized, cleaned atomic.Int32

	// Two nodes pointing at each other, with a finalizer each.
	a, b := &Node{}, &Node{}
	a.next, b.next = b, a
	runtime.SetFinalizer(a, func(*Node) { finalized.Add(1) })
	runtime.SetFinalizer(b, func(*Node) { finalized.Add(1) })
	// The same cycle, with a cleanup each.
	c, d := &Node{}, &Node{}
	c.next, d.next = d, c
	runtime.AddCleanup(c, func(int) { cleaned.Add(1) }, 0)
	runtime.AddCleanup(d, func(int) { cleaned.Add(1) }, 0)
	a, b, c, d = nil, nil, nil, nil
	settle()
	fmt.Println("cycle: finalizers run:", finalized.Load(), "- cleanups run:", cleaned.Load())

	// A finalizer receives the object, so it can store it somewhere: resurrection.
	var runs atomic.Int32
	e := &Node{}
	runtime.SetFinalizer(e, func(n *Node) { runs.Add(1); saved = n })
	e = nil
	settle()
	fmt.Println("finalizer runs:", runs.Load(), "- object brought back:", saved != nil)
	saved = nil
	settle()
	fmt.Println("after it is dropped again, finalizer runs:", runs.Load())

	// Any number of cleanups can be attached to one object.
	var both atomic.Int32
	f := &Node{}
	runtime.AddCleanup(f, func(int) { both.Add(1) }, 1)
	runtime.AddCleanup(f, func(int) { both.Add(1) }, 2)
	f = nil
	settle()
	fmt.Println("two cleanups on one object, run:", both.Load())
}
