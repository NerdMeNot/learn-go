package main

import (
	"container/heap"
	"fmt"
)

// IntHeap is container/heap's own example type: five methods, by hand.
type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *IntHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *IntHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

func main() {
	h := &IntHeap{5, 2, 8}
	heap.Init(h)
	heap.Push(h, 1)
	fmt.Println("smallest:", heap.Pop(h).(int)) // every Pop needs an assertion
	heap.Push(h, "3")                           // builds: heap.Push takes any
	fmt.Println("smallest:", heap.Pop(h))
}
