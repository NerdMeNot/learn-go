//go:build wrong

// Two tests whose want is wrong on purpose, to see how a failure reads.
// Run with: go test -tags wrong -run Wrong
package orders_test

import (
	"reflect"
	"testing"

	"example.com/orders"
)

// The want says 2 pears; the order has 1.
func TestWrongQty(t *testing.T) {
	got, _ := orders.Parse("A1 apple:2:50 pear:1:75 #gift")
	want := orders.Order{ID: "A1", Lines: []orders.Line{{"apple", 2, 50}, {"pear", 2, 75}}, Tags: []string{"gift"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Parse() = %+v, want %+v", got, want)
	}
}

// The want has an empty slice of tags; Parse returns nil.
func TestWrongEmpty(t *testing.T) {
	got, _ := orders.Parse("D4 plum:1:30")
	want := orders.Order{ID: "D4", Lines: []orders.Line{{"plum", 1, 30}}, Tags: []string{}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Parse() = %+v, want %+v", got, want)
	}
}
