//go:build gotcha

// Comparing errors with cmp.Diff and no option: errors are structs with
// unexported fields.
package orders_test

import (
	"fmt"
	"testing"

	"example.com/orders"
	"github.com/google/go-cmp/cmp"
)

func TestErrorsWithoutOption(t *testing.T) {
	_, err := orders.Parse("C3 apple:two:50")
	want := fmt.Errorf("line %q: %w", "apple:two:50", orders.ErrBadLine)
	if diff := cmp.Diff(want, err); diff != "" {
		t.Errorf("Parse() error mismatch (-want +got):\n%s", diff)
	}
}
