//go:build wrong

// The same two wrong wants as the standard-library version, reported by is.Equal.
package orders_test

import (
	"testing"

	"example.com/orders"
	"github.com/matryer/is"
)

func TestWrongQty(t *testing.T) {
	is := is.New(t)
	got, _ := orders.Parse("A1 apple:2:50 pear:1:75 #gift")
	want := orders.Order{ID: "A1", Lines: []orders.Line{{"apple", 2, 50}, {"pear", 2, 75}}, Tags: []string{"gift"}}
	is.Equal(got, want) // the parsed order
}

func TestWrongEmpty(t *testing.T) {
	is := is.New(t)
	got, _ := orders.Parse("D4 plum:1:30")
	want := orders.Order{ID: "D4", Lines: []orders.Line{{"plum", 1, 30}}, Tags: []string{}}
	is.Equal(got, want) // the parsed order
}
