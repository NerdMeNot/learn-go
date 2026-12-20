//go:build gotcha

package orders_test

import (
	"testing"

	"example.com/orders"
	"github.com/stretchr/testify/assert"
)

// assert does not stop the test: after a failed NoError the next line still runs.
func TestAssertGoesOn(t *testing.T) {
	got, err := orders.Parse("C3 apple:two:50")
	assert.NoError(t, err)
	assert.Equal(t, "apple", got.Lines[0].SKU)
}

// The arguments are (expected, actual). Swapped, the message calls the right
// value "expected".
func TestSwapped(t *testing.T) {
	got, _ := orders.Parse("A1 apple:2:50 pear:1:75")
	assert.Equal(t, got.Total(), 200)
}

// Equal compares types too: an int and an int64 that hold the same number differ.
func TestTypes(t *testing.T) {
	got, _ := orders.Parse("A1 apple:2:50 pear:1:75")
	var fromDB int64 = 175
	assert.Equal(t, fromDB, got.Total())
}
