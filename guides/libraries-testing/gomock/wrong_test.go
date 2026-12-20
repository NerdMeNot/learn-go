//go:build wrong

package orders_test

import (
	"testing"

	"example.com/orders"
	"go.uber.org/mock/gomock"
)

// The expected order says 2 pears; Place saves the order it parsed, with 1.
func TestWrongArgument(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := NewMockStore(ctrl)
	want := orders.Order{ID: "A1", Lines: []orders.Line{{"apple", 2, 50}, {"pear", 2, 75}}}
	store.EXPECT().Save(gomock.Any(), want).Return(nil)

	orders.Place(t.Context(), store, "A1 apple:2:50 pear:1:75")
}

// A free order is refused before Save, so the expected call never comes.
func TestWrongMissingCall(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := NewMockStore(ctrl)
	store.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil)

	orders.Place(t.Context(), store, "E5 sample:1:0")
}
