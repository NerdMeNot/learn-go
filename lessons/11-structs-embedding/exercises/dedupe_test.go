package points

import (
	"slices"
	"testing"
)

func TestDedupe(t *testing.T) {
	in := []Point{{1, 2}, {3, 4}, {1, 2}, {2, 1}, {3, 4}}
	want := []Point{{1, 2}, {3, 4}, {2, 1}}
	if got := Dedupe(in); !slices.Equal(got, want) {
		t.Errorf("Dedupe(%v) = %v, want %v", in, got, want)
	}
}

func TestOrderMatters(t *testing.T) {
	// {1, 2} and {2, 1} are different points.
	in := []Point{{2, 1}, {1, 2}}
	if got := Dedupe(in); !slices.Equal(got, in) {
		t.Errorf("Dedupe(%v) = %v, want %v", in, got, in)
	}
}

func TestEmpty(t *testing.T) {
	got := Dedupe(nil)
	if got == nil || len(got) != 0 {
		t.Errorf("Dedupe(nil) = %#v, want an empty, non-nil slice", got)
	}
}
