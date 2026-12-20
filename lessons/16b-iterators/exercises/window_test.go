package window

import (
	"fmt"
	"slices"
	"testing"
)

func TestPairs(t *testing.T) {
	got := slices.Collect(Window(slices.Values([]int{1, 2, 3, 4}), 2))
	if fmt.Sprint(got) != "[[1 2] [2 3] [3 4]]" {
		t.Errorf("Window([1 2 3 4], 2) = %v, want [[1 2] [2 3] [3 4]]", got)
	}
}

func TestWindowsAreIndependent(t *testing.T) {
	// Collect keeps every slice: if Window reuses one buffer, they all change together.
	got := slices.Collect(Window(slices.Values([]string{"a", "b", "c", "d"}), 3))
	if fmt.Sprint(got) != "[[a b c] [b c d]]" {
		t.Errorf("Window([a b c d], 3) collected = %v, want [[a b c] [b c d]]", got)
	}
}

func TestTooShort(t *testing.T) {
	if got := slices.Collect(Window(slices.Values([]int{1, 2}), 3)); len(got) != 0 {
		t.Errorf("Window([1 2], 3) = %v, want no windows", got)
	}
}

func TestZero(t *testing.T) {
	if got := slices.Collect(Window(slices.Values([]int{1, 2}), 0)); len(got) != 0 {
		t.Errorf("Window([1 2], 0) = %v, want no windows", got)
	}
}

func TestBreakEarly(t *testing.T) {
	var first []int
	for w := range Window(slices.Values([]int{5, 6, 7, 8}), 2) {
		first = w
		break // a Window that ignores yield's false panics here
	}
	if !slices.Equal(first, []int{5, 6}) {
		t.Errorf("first window = %v, want [5 6]", first)
	}
}
