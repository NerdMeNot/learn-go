//go:build wrong

// The same two wrong wants as the standard-library version, reported by cmp.Diff.
package orders_test

import (
	"testing"

	"example.com/orders"
	"github.com/google/go-cmp/cmp"
)

func TestWrongQty(t *testing.T) {
	got, _ := orders.Parse("A1 apple:2:50 pear:1:75 #gift")
	want := orders.Order{ID: "A1", Lines: []orders.Line{{"apple", 2, 50}, {"pear", 2, 75}}, Tags: []string{"gift"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Parse() mismatch (-want +got):\n%s", diff)
	}
}

func TestWrongEmpty(t *testing.T) {
	got, _ := orders.Parse("D4 plum:1:30")
	want := orders.Order{ID: "D4", Lines: []orders.Line{{"plum", 1, 30}}, Tags: []string{}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Parse() mismatch (-want +got):\n%s", diff)
	}
}
