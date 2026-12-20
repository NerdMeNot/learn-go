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

// Pop removes and returns the smallest item. On an empty heap it returns the
// zero value of T and false.
func (h *Heap[T]) Pop() (T, bool) {
	var zero T
	if len(h.items) == 0 {
		return zero, false
	}
	top := h.items[0]
	last := len(h.items) - 1
	h.items[0] = h.items[last]
	h.items[last] = zero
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
