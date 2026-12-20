package swap

import "testing"

func TestSwap(t *testing.T) {
	x, y := 1, 2
	Swap(&x, &y)
	if x != 2 || y != 1 {
		t.Errorf("after Swap: x = %d, y = %d, want 2 and 1", x, y)
	}
}

func TestSamePointer(t *testing.T) {
	x := 7
	Swap(&x, &x)
	if x != 7 {
		t.Errorf("Swap(&x, &x) changed x to %d, want 7", x)
	}
}

func TestSliceElements(t *testing.T) {
	s := []int{1, 2, 3}
	Swap(&s[0], &s[2])
	if s[0] != 3 || s[2] != 1 {
		t.Errorf("after Swap(&s[0], &s[2]): %v, want [3 2 1]", s)
	}
}
