package generic

// Heap keeps the smallest item, by cmp, on top. Make one with NewHeap.
type Heap[T any] struct {
	items []T
	cmp   func(a, b T) int
}

// NewHeap returns an empty heap ordered by cmp (negative: a comes first).
func NewHeap[T any](cmp func(a, b T) int) *Heap[T] {
	return &Heap[T]{cmp: cmp}
}

// Len is the number of items in the heap.
func (h *Heap[T]) Len() int { return len(h.items) }

// Push adds x.
func (h *Heap[T]) Push(x T) {
	panic("TODO: append x, then swap it with its parent ((i-1)/2) while it is smaller")
}

// Pop removes and returns the smallest item. On an empty heap it returns the
// zero value of T and false.
func (h *Heap[T]) Pop() (T, bool) {
	panic("TODO: var zero T for the empty case; else move the last item to the top and sift it down")
}
