package group

import (
	"maps"
	"slices"
	"testing"
)

func TestByLength(t *testing.T) {
	got := ByLength([]string{"go", "is", "fun", "a", "map"})
	want := map[int][]string{1: {"a"}, 2: {"go", "is"}, 3: {"fun", "map"}}
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("ByLength = %v, want %v", got, want)
	}
}

func TestByLengthNoWords(t *testing.T) {
	for _, words := range [][]string{nil, {}} {
		got := ByLength(words)
		if got == nil {
			t.Fatalf("ByLength(%#v) returned a nil map: writing to it would panic", words)
		}
		if len(got) != 0 {
			t.Errorf("ByLength(%#v) = %v, want an empty map", words, got)
		}
		got[5] = []string{"added"} // must not panic
	}
}
