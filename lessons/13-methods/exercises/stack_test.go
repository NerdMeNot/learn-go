package stack

import "testing"

func TestPushPop(t *testing.T) {
	var s Stack // the zero value must work
	s.Push(1)
	s.Push(2)
	s.Push(3)
	if s.Len() != 3 {
		t.Fatalf("Len() = %d after three pushes, want 3", s.Len())
	}
	for _, want := range []int{3, 2, 1} {
		got, ok := s.Pop()
		if !ok || got != want {
			t.Fatalf("Pop() = %d, %v; want %d, true", got, ok, want)
		}
	}
}

func TestPopEmpty(t *testing.T) {
	var s Stack
	got, ok := s.Pop()
	if ok || got != 0 {
		t.Fatalf("Pop() on an empty stack = %d, %v; want 0, false", got, ok)
	}
	if s.Len() != 0 {
		t.Fatalf("Len() = %d after popping an empty stack, want 0", s.Len())
	}
}

func TestPushAfterPop(t *testing.T) {
	var s Stack
	s.Push(1)
	s.Pop()
	s.Push(9)
	if got, _ := s.Pop(); got != 9 {
		t.Fatalf("Pop() = %d, want 9", got)
	}
}
