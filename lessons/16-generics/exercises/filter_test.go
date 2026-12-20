package generic

import (
	"slices"
	"strings"
	"testing"
)

func TestFilterInts(t *testing.T) {
	got := Filter([]int{1, 2, 3, 4, 5, 6}, func(n int) bool { return n%2 == 0 })
	if want := []int{2, 4, 6}; !slices.Equal(got, want) {
		t.Errorf("even numbers: got %v, want %v", got, want)
	}
}

func TestFilterStrings(t *testing.T) {
	got := Filter([]string{"go", "Rust", "C", "Gleam"}, func(s string) bool { return strings.ToUpper(s[:1]) == "G" })
	if want := []string{"go", "Gleam"}; !slices.Equal(got, want) {
		t.Errorf("starts with g: got %v, want %v", got, want)
	}
}

type point struct{ x, y int }

func TestFilterStructs(t *testing.T) {
	got := Filter([]point{{0, 0}, {1, 2}, {0, 5}}, func(p point) bool { return p.x == 0 })
	if want := []point{{0, 0}, {0, 5}}; !slices.Equal(got, want) {
		t.Errorf("on the y axis: got %v, want %v", got, want)
	}
}

func TestFilterEmptyIsNotNil(t *testing.T) {
	for name, in := range map[string][]int{"nil input": nil, "empty input": {}, "nothing kept": {1, 3}} {
		got := Filter(in, func(n int) bool { return n%2 == 0 })
		if got == nil || len(got) != 0 {
			t.Errorf("%s: got %#v, want an empty, non-nil slice", name, got)
		}
	}
}
