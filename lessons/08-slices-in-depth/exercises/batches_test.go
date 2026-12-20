package slicing

import (
	"slices"
	"testing"
)

func TestBatches(t *testing.T) {
	items := []string{"a", "b", "c", "d", "e"}
	got := Batches(items, 2)
	want := [][]string{{"a", "b"}, {"c", "d"}, {"e"}}
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("Batches(%q, 2) = %q, want %q", items, got, want)
	}
	if got := Batches(nil, 3); len(got) != 0 {
		t.Errorf("Batches(nil, 3) = %q, want no batches", got)
	}
	if got := Batches([]string{"a", "b"}, 5); !slices.EqualFunc(got, [][]string{{"a", "b"}}, slices.Equal) {
		t.Errorf("Batches([a b], 5) = %q, want [[a b]]", got)
	}
}

func TestBatchesAppendIsSafe(t *testing.T) {
	items := []string{"a", "b", "c", "d"}
	batches := Batches(items, 2)
	_ = append(batches[0], "x")
	if batches[1][0] != "c" {
		t.Errorf("appending to the first batch changed the second: %q", batches[1])
	}
	if items[2] != "c" {
		t.Errorf("appending to the first batch changed items: %q", items)
	}
}
