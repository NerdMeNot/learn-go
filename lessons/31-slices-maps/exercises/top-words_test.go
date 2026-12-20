package words

import (
	"maps"
	"slices"
	"testing"
)

func TestTop(t *testing.T) {
	counts := map[string]int{"the": 5, "go": 3, "map": 3, "a": 3, "slice": 1}
	cases := []struct {
		n    int
		want []Entry
	}{
		{2, []Entry{{"the", 5}, {"a", 3}}},
		{4, []Entry{{"the", 5}, {"a", 3}, {"go", 3}, {"map", 3}}},
		{10, []Entry{{"the", 5}, {"a", 3}, {"go", 3}, {"map", 3}, {"slice", 1}}},
		{0, []Entry{}},
	}
	for _, c := range cases {
		// Run each case several times: a map's order changes between loops.
		for range 5 {
			if got := Top(counts, c.n); !slices.Equal(got, c.want) {
				t.Fatalf("Top(counts, %d) = %v, want %v", c.n, got, c.want)
			}
		}
	}
}

func TestTopEmptyAndUnchanged(t *testing.T) {
	if got := Top(map[string]int{}, 3); len(got) != 0 {
		t.Errorf("Top(empty map, 3) = %v, want no entries", got)
	}
	counts := map[string]int{"b": 1, "a": 1}
	before := maps.Clone(counts)
	Top(counts, 1)
	if !maps.Equal(counts, before) {
		t.Errorf("Top changed its input: %v, was %v", counts, before)
	}
}
