package main

import (
	"cmp"
	"fmt"
)

// Heap keeps its smallest item (by cmp) on top. The zero value is not ready;
// use NewHeap.
type Heap[T any] struct {
	items []T
	cmp   func(a, b T) int
}

func NewHeap[T any](cmp func(a, b T) int) *Heap[T] { return &Heap[T]{cmp: cmp} }

func (h *Heap[T]) Len() int { return len(h.items) }

func (h *Heap[T]) Push(x T) {
	h.items = append(h.items, x)
	for i := len(h.items) - 1; i > 0; {
		parent := (i - 1) / 2
		if h.cmp(h.items[i], h.items[parent]) >= 0 {
			break
		}
		h.items[i], h.items[parent] = h.items[parent], h.items[i]
		i = parent
	}
}

// Pop removes and returns the smallest item, or the zero value and false.
func (h *Heap[T]) Pop() (T, bool) {
	var zero T
	if len(h.items) == 0 {
		return zero, false
	}
	top := h.items[0]
	last := len(h.items) - 1
	h.items[0] = h.items[last]
	h.items[last] = zero // let the garbage collector have it
	h.items = h.items[:last]
	for i := 0; ; {
		small, l, r := i, 2*i+1, 2*i+2
		if l < last && h.cmp(h.items[l], h.items[small]) < 0 {
			small = l
		}
		if r < last && h.cmp(h.items[r], h.items[small]) < 0 {
			small = r
		}
		if small == i {
			break
		}
		h.items[i], h.items[small] = h.items[small], h.items[i]
		i = small
	}
	return top, true
}

type Task struct {
	Name     string
	Priority int
}

func main() {
	nums := NewHeap(cmp.Compare[int])
	for _, n := range []int{5, 2, 8, 1} {
		nums.Push(n)
	}
	for nums.Len() > 0 {
		n, _ := nums.Pop()
		fmt.Print(n, " ")
	}
	fmt.Println()

	tasks := NewHeap(func(a, b Task) int { return cmp.Compare(a.Priority, b.Priority) })
	tasks.Push(Task{"deploy", 2})
	tasks.Push(Task{"fix outage", 0})
	top, _ := tasks.Pop()
	fmt.Println("first:", top.Name)
	// tasks.Push("write docs") would not build: a string is not a Task.

	_, ok := NewHeap(cmp.Compare[string]).Pop()
	fmt.Println("pop on empty:", ok)
}
