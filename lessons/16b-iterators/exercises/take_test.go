package take

import (
	"slices"
	"testing"
)

// naturals counts how many values it has produced.
func naturals(produced *int) func(func(int) bool) {
	return func(yield func(int) bool) {
		for n := 1; ; n++ {
			*produced++
			if !yield(n) {
				return
			}
		}
	}
}

func TestFirstThree(t *testing.T) {
	var produced int
	got := slices.Collect(Take(naturals(&produced), 3))
	if !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("Take(naturals, 3) = %v, want [1 2 3]", got)
	}
	if produced != 3 {
		t.Errorf("the source produced %d values for Take(_, 3), want 3", produced)
	}
}

func TestZero(t *testing.T) {
	var produced int
	got := slices.Collect(Take(naturals(&produced), 0))
	if len(got) != 0 || produced != 0 {
		t.Errorf("Take(naturals, 0) = %v after %d values from the source, want [] and 0", got, produced)
	}
}

func TestShorterSource(t *testing.T) {
	got := slices.Collect(Take(slices.Values([]string{"a", "b"}), 5))
	if !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("Take([a b], 5) = %v, want [a b]", got)
	}
}

func TestBreakEarly(t *testing.T) {
	var produced int
	for v := range Take(naturals(&produced), 10) {
		if v == 2 {
			break // a Take that ignores yield's false panics here
		}
	}
	if produced != 2 {
		t.Errorf("after a break at 2, the source produced %d values, want 2", produced)
	}
}
