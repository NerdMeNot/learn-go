package store

import (
	"os"
	"path/filepath"
	"shop/orderstest"
	"shop/refunds"
	"testing"
)

// A real SQLite database with one $40 order in it, gone when the test ends.
func TestOrders(t *testing.T) {
	orderstest.Run(t, func(t *testing.T) refunds.Orders {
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
	})
}
