// The standard library only: a table of cases, reflect.DeepEqual, errors.Is and a
// hand-written fake for the Store interface.
package orders_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"example.com/orders"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want orders.Order
	}{
		{"two lines", "A1 apple:2:50 pear:1:75", orders.Order{
			ID: "A1", Lines: []orders.Line{{"apple", 2, 50}, {"pear", 1, 75}},
		}},
		{"tags", "B2 fig:3:20 #gift #rush", orders.Order{
			ID: "B2", Lines: []orders.Line{{"fig", 3, 20}}, Tags: []string{"gift", "rush"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := orders.Parse(tt.in)
			if err != nil {
				t.Fatalf("Parse(%q): %v", tt.in, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Parse(%q) = %+v, want %+v", tt.in, got, tt.want)
			}
		})
	}
}

func TestParseBadLine(t *testing.T) {
	_, err := orders.Parse("C3 apple:two:50")
	if !errors.Is(err, orders.ErrBadLine) {
		t.Errorf("Parse error = %v, want one wrapping ErrBadLine", err)
	}
}

// fakeStore keeps what it is given, or fails with err.
type fakeStore struct {
	saved []orders.Order
	err   error
}

func (f *fakeStore) Save(_ context.Context, o orders.Order) error {
	if f.err != nil {
		return f.err
	}
	f.saved = append(f.saved, o)
	return nil
}

func TestPlace(t *testing.T) {
	store := &fakeStore{}
	total, err := orders.Place(t.Context(), store, "A1 apple:2:50 pear:1:75")
	if err != nil {
		t.Fatalf("Place: %v", err)
	}
	if total != 175 || len(store.saved) != 1 || store.saved[0].ID != "A1" {
		t.Errorf("Place = %d, saved %+v; want 175 and order A1 saved", total, store.saved)
	}
}

func TestPlaceStoreDown(t *testing.T) {
	down := errors.New("connection refused")
	_, err := orders.Place(t.Context(), &fakeStore{err: down}, "A1 apple:2:50")
	if !errors.Is(err, down) {
		t.Errorf("Place error = %v, want one wrapping %v", err, down)
	}
}
