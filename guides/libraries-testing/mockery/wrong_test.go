//go:build wrong

package orders_test

import (
	"testing"

	"example.com/orders"
	"github.com/stretchr/testify/mock"
)

// The expected order says 2 pears; Place saves the order it parsed, with 1.
func TestWrongArgument(t *testing.T) {
	store := NewMockStore(t)
	want := orders.Order{ID: "A1", Lines: []orders.Line{{"apple", 2, 50}, {"pear", 2, 75}}}
	store.EXPECT().Save(mock.Anything, want).Return(nil)

	orders.Place(t.Context(), store, "A1 apple:2:50 pear:1:75")
}

// The expectation has no Return: the generated Save does not know what to return.
func TestWrongNoReturn(t *testing.T) {
	store := NewMockStore(t)
	store.EXPECT().Save(mock.Anything, mock.Anything)

	orders.Place(t.Context(), store, "A1 apple:2:50")
}
