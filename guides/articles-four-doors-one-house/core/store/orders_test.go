package store

import (
	"errors"
	"os"
	"path/filepath"
	"shop/refunds"
	"testing"
)

// newOrders is a real SQLite database with one $40 order in it,
// gone when the test ends.
func newOrders(t *testing.T) *Orders {
	orders, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { orders.Close() })
	schema, err := os.ReadFile("../schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := orders.db.Exec(string(schema)); err != nil {
		t.Fatal(err)
	}
	return orders
}

func TestRemembersRefunds(t *testing.T) {
	orders := newOrders(t)
	for _, amount := range []int{15, 5} {
		if err := orders.AddRefund(t.Context(), 1, amount); err != nil {
			t.Fatal(err)
		}
	}
	got, err := orders.Find(t.Context(), 1)
	if want := (refunds.Order{Paid: 40, Refunded: 20}); err != nil || got != want {
		t.Fatalf("got %+v, %v, want %+v", got, err, want)
	}
}

func TestMissingOrder(t *testing.T) {
	_, err := newOrders(t).Find(t.Context(), 999)
	if !errors.Is(err, refunds.ErrNoOrder) {
		t.Fatalf("got %v, want ErrNoOrder", err)
	}
}
