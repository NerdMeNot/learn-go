package generic

import (
	"cmp"
	"slices"
	"strings"
	"testing"
)

func drain[T any](h *Heap[T]) []T {
	var out []T
	for h.Len() > 0 {
		x, ok := h.Pop()
		if !ok {
			break
		}
		out = append(out, x)
	}
	return out
}

func TestIntsComeOutSorted(t *testing.T) {
	h := NewHeap(cmp.Compare[int])
	in := []int{5, 3, 9, 1, 3, 7, 0, 3}
	for _, n := range in {
		h.Push(n)
	}
	want := slices.Sorted(slices.Values(in))
	if got := drain(h); !slices.Equal(got, want) {
		t.Errorf("popped %v, want %v (duplicates included)", got, want)
	}
}

func TestStringsByLength(t *testing.T) {
	h := NewHeap(func(a, b string) int { return cmp.Compare(len(a), len(b)) })
	for _, w := range strings.Fields("generics need careful constraints") {
		h.Push(w)
	}
	first, _ := h.Pop()
	if first != "need" {
		t.Errorf("shortest word: got %q, want \"need\"", first)
	}
}

type task struct {
	name     string
	priority int
}

func TestPushAfterPop(t *testing.T) {
	h := NewHeap(func(a, b task) int { return cmp.Compare(a.priority, b.priority) })
	h.Push(task{"deploy", 2})
	h.Push(task{"lunch", 5})
	if top, _ := h.Pop(); top.name != "deploy" {
		t.Fatalf("first pop: got %q, want \"deploy\"", top.name)
	}
	h.Push(task{"outage", 0})
	h.Push(task{"review", 3})
	var names []string
	for _, x := range drain(h) {
		names = append(names, x.name)
	}
	if want := []string{"outage", "review", "lunch"}; !slices.Equal(names, want) {
		t.Errorf("after more pushes: got %v, want %v", names, want)
	}
}

func TestEmptyPop(t *testing.T) {
	h := NewHeap(cmp.Compare[string])
	x, ok := h.Pop()
	if ok || x != "" {
		t.Errorf("Pop on empty: got %q, %v; want \"\", false", x, ok)
	}
	if h.Len() != 0 {
		t.Errorf("Len after an empty Pop: got %d, want 0", h.Len())
	}
}
