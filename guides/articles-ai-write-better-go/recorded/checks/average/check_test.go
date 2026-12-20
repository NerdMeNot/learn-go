package main

import "testing"

func TestAverage(t *testing.T) {
	if got := Average(nil); got != 0 {
		t.Fatalf("Average(nil) = %v, want 0", got)
	}
	items := []Item{{"a", 1}, {"b", 2}, {"c", 6}}
	if got := Average(items); got != 3 {
		t.Fatalf("Average = %v, want 3", got)
	}
}
