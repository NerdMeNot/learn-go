// gomock: the test declares which calls it expects on a generated MockStore, and the
// controller fails the test on a call it did not expect or one that never came.
package orders_test

import (
	"errors"
	"testing"

	"example.com/orders"
	"go.uber.org/mock/gomock"
)

func TestPlace(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := NewMockStore(ctrl)
	want := orders.Order{ID: "A1", Lines: []orders.Line{{"apple", 2, 50}, {"pear", 1, 75}}}
	store.EXPECT().Save(gomock.Any(), want).Return(nil).Times(1)

	total, err := orders.Place(t.Context(), store, "A1 apple:2:50 pear:1:75")
	if err != nil || total != 175 {
		t.Fatalf("Place = %d, %v; want 175, nil", total, err)
	}
}

func TestPlaceStoreDown(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := NewMockStore(ctrl)
	down := errors.New("connection refused")
	store.EXPECT().Save(gomock.Any(), gomock.Any()).Return(down)

	if _, err := orders.Place(t.Context(), store, "A1 apple:2:50"); !errors.Is(err, down) {
		t.Errorf("Place error = %v, want one wrapping %v", err, down)
	}
}
