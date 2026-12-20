//go:build gotcha

package orders_test

import (
	"testing"

	"example.com/orders"
	"gotest.tools/v3/assert"
)

// assert.Equal uses ==, so it is for comparable values. An Order holds slices.
func TestEqualOnStruct(t *testing.T) {
	got, _ := orders.Parse("D4 plum:1:30")
	assert.Equal(t, got, orders.Order{ID: "D4", Lines: []orders.Line{{"plum", 1, 30}}})
}
