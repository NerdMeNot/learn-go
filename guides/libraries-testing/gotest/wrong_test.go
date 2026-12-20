//go:build wrong

// The same two wrong wants as the standard-library version, reported by
// assert.DeepEqual.
package orders_test

import (
	"testing"

	"example.com/orders"
	"gotest.tools/v3/assert"
)

func TestWrongQty(t *testing.T) {
	got, _ := orders.Parse("A1 apple:2:50 pear:1:75 #gift")
	want := orders.Order{ID: "A1", Lines: []orders.Line{{"apple", 2, 50}, {"pear", 2, 75}}, Tags: []string{"gift"}}
	assert.DeepEqual(t, got, want)
}

func TestWrongEmpty(t *testing.T) {
	got, _ := orders.Parse("D4 plum:1:30")
	want := orders.Order{ID: "D4", Lines: []orders.Line{{"plum", 1, 30}}, Tags: []string{}}
	assert.DeepEqual(t, got, want)
}
