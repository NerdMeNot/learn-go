// go-cmp: cmp.Diff in place of reflect.DeepEqual, with options for what "equal" means.
package orders_test

import (
	"testing"

	"example.com/orders"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    orders.Order
		wantErr error
	}{
		{"two lines", "A1 apple:2:50 pear:1:75", orders.Order{
			ID: "A1", Lines: []orders.Line{{"apple", 2, 50}, {"pear", 1, 75}},
		}, nil},
		{"no tags is the same as empty tags", "D4 plum:1:30", orders.Order{
			ID: "D4", Lines: []orders.Line{{"plum", 1, 30}}, Tags: []string{},
		}, nil},
		{"bad line", "C3 apple:two:50", orders.Order{}, orders.ErrBadLine},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := orders.Parse(tt.in)
			// EquateErrors compares errors with errors.Is; EquateEmpty makes nil and
			// empty slices equal.
			if diff := cmp.Diff(tt.wantErr, err, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("Parse(%q) error mismatch (-want +got):\n%s", tt.in, diff)
			}
			if diff := cmp.Diff(tt.want, got, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("Parse(%q) mismatch (-want +got):\n%s", tt.in, diff)
			}
		})
	}
}
