// gotest.tools/v3: assert.Assert prints the expression that failed, assert.DeepEqual is
// go-cmp underneath, and golden compares output with a file in testdata/.
package orders_test

import (
	"errors"
	"fmt"
	"testing"

	"example.com/orders"
	"gotest.tools/v3/assert"
	"gotest.tools/v3/golden"
)

func TestParse(t *testing.T) {
	got, err := orders.Parse("B2 fig:3:20 #gift #rush")
	assert.NilError(t, err)
	assert.DeepEqual(t, got, orders.Order{
		ID: "B2", Lines: []orders.Line{{"fig", 3, 20}}, Tags: []string{"gift", "rush"},
	})
	assert.Equal(t, got.Total(), 60)
}

func TestParseBadLine(t *testing.T) {
	_, err := orders.Parse("C3 apple:two:50")
	assert.Assert(t, errors.Is(err, orders.ErrBadLine))
	assert.ErrorContains(t, err, "bad line")
}

// The receipt is compared with testdata/receipt.golden; go test -update rewrites it.
func TestReceipt(t *testing.T) {
	o, err := orders.Parse("A1 apple:2:50 pear:1:75")
	assert.NilError(t, err)
	receipt := ""
	for _, l := range o.Lines {
		receipt += fmt.Sprintf("%-6s %2d x %3d\n", l.SKU, l.Qty, l.Cents)
	}
	receipt += fmt.Sprintf("total  %10d\n", o.Total())
	golden.Assert(t, receipt, "receipt.golden")
}
