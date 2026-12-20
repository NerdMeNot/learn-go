// Package orderstest is the behaviour every home for orders has to have.
// Each adapter for the Orders port runs the same tests.
package orderstest

import (
	"errors"
	"shop/refunds"
	"sync"
	"sync/atomic"
	"testing"
)

var errJustLooking = errors.New("just looking")

// look reads an order without changing it, by saying no to the refund.
func look(t *testing.T, orders refunds.Orders, id int) refunds.Order {
	var got refunds.Order
	err := orders.AddRefundIf(t.Context(), id, 1, func(o refunds.Order) error {
		got = o
		return errJustLooking
	})
	if !errors.Is(err, errJustLooking) {
		t.Fatal(err)
	}
	return got
}

func always(refunds.Order) error { return nil }

// Run tests an adapter. newOrders must return a fresh, empty home that has
// one order in it: number 1, paid $40.
func Run(t *testing.T, newOrders func(t *testing.T) refunds.Orders) {
	t.Run("remembers refunds", func(t *testing.T) {
		orders := newOrders(t)
		for _, amount := range []int{15, 5} {
			if err := orders.AddRefundIf(t.Context(), 1, amount, always); err != nil {
				t.Fatal(err)
			}
		}
		got := look(t, orders, 1)
		if want := (refunds.Order{Paid: 40, Refunded: 20}); got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})

	t.Run("says when there's no such order", func(t *testing.T) {
		err := newOrders(t).AddRefundIf(t.Context(), 999, 40, always)
		if !errors.Is(err, refunds.ErrNoOrder) {
			t.Fatalf("got %v, want ErrNoOrder", err)
		}
	})

	t.Run("saves nothing when the answer is no", func(t *testing.T) {
		orders := newOrders(t)
		no := errors.New("no")
		err := orders.AddRefundIf(t.Context(), 1, 40, func(refunds.Order) error { return no })
		if !errors.Is(err, no) || look(t, orders, 1).Refunded != 0 {
			t.Fatalf("got %v, then %+v", err, look(t, orders, 1))
		}
	})

	t.Run("only one gets the last $40", func(t *testing.T) {
		orders := newOrders(t)
		onlyTheFirst := func(o refunds.Order) error {
			if o.Refunded > 0 {
				return refunds.TooMuch{Asked: 40, Left: 0}
			}
			return nil
		}

		var yes atomic.Int32
		var wg sync.WaitGroup
		for range 20 {
			wg.Go(func() {
				err := orders.AddRefundIf(t.Context(), 1, 40, onlyTheFirst)
				var tooMuch refunds.TooMuch
				switch {
				case err == nil:
					yes.Add(1)
				case !errors.As(err, &tooMuch):
					t.Error(err)
				}
			})
		}
		wg.Wait()

		if yes.Load() != 1 {
			t.Fatalf("20 asked for the same $40 at once, %d got it", yes.Load())
		}
	})
}
