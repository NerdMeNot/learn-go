// mockery: a testify/mock MockStore generated from the Store interface, with typed
// EXPECT() helpers. NewMockStore checks the expectations when the test ends.
package orders_test

import (
	"errors"
	"testing"

	"example.com/orders"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestPlace(t *testing.T) {
	store := NewMockStore(t)
	want := orders.Order{ID: "A1", Lines: []orders.Line{{"apple", 2, 50}, {"pear", 1, 75}}}
	store.EXPECT().Save(mock.Anything, want).Return(nil).Once()

	total, err := orders.Place(t.Context(), store, "A1 apple:2:50 pear:1:75")
	require.NoError(t, err)
	assert.Equal(t, 175, total)
}

func TestPlaceStoreDown(t *testing.T) {
	store := NewMockStore(t)
	down := errors.New("connection refused")
	store.EXPECT().Save(mock.Anything, mock.Anything).Return(down)

	_, err := orders.Place(t.Context(), store, "A1 apple:2:50")
	assert.ErrorIs(t, err, down)
}
