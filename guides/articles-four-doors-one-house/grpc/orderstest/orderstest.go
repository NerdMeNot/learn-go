// Package orderstest is the behaviour every home for orders has to have.
// Each adapter for the Orders port runs the same tests.
package orderstest

import (
	"errors"
	"shop/refunds"
	"testing"
)

// Run tests an adapter. newOrders must return a fresh, empty home that has
// one order in it: number 1, paid $40.
func Run(t *testing.T, newOrders func(t *testing.T) refunds.Orders) {
	t.Run("remembers refunds", func(t *testing.T) {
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
	})

	t.Run("says when there's no such order", func(t *testing.T) {
		_, err := newOrders(t).Find(t.Context(), 999)
		if !errors.Is(err, refunds.ErrNoOrder) {
			t.Fatalf("got %v, want ErrNoOrder", err)
		}
	})
}
