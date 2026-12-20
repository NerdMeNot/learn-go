package refunds_test

import (
	"context"
	"errors"
	"shop/memory"
	"shop/refunds"
	"testing"
)

// payments and notifier are fakes for the two things we don't control.
type payments struct {
	paid []int
	err  error
}

func (p *payments) Pay(_ context.Context, _, amount int) error {
	if p.err != nil {
		return p.err
	}
	p.paid = append(p.paid, amount)
	return nil
}

type notifier struct{ told []string }

func (n *notifier) Notify(_ context.Context, _ int, message string) error {
	n.told = append(n.told, message)
	return nil
}

func TestRefund(t *testing.T) {
	tests := []struct {
		name     string
		refunded int // already given back, on a $40 order
		ask      int
		want     error
	}{
		{"all of it", 0, 40, nil},
		{"some of it", 0, 15, nil},
		{"the rest of it", 15, 25, nil},
		{"an extra zero", 0, 400, refunds.TooMuch{Asked: 400, Left: 40}},
		{"one dollar too many", 0, 41, refunds.TooMuch{Asked: 41, Left: 40}},
		{"all of it, twice", 40, 40, refunds.TooMuch{Asked: 40, Left: 0}},
		{"nothing", 0, 0, refunds.ErrNotPositive},
		{"less than nothing", 0, -40, refunds.ErrNotPositive},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orders := memory.NewOrders(map[int]refunds.Order{1: {Paid: 40, Refunded: tt.refunded}})
			pay, tell := &payments{}, &notifier{}

			err := refunds.New(orders, pay, tell).Refund(t.Context(), 1, tt.ask)

			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
			// A yes pays once and tells the customer. A no does neither.
			wantOnce := 0
			if tt.want == nil {
				wantOnce = 1
			}
			if len(pay.paid) != wantOnce || len(tell.told) != wantOnce {
				t.Fatalf("paid %v, told %v", pay.paid, tell.told)
			}
		})
	}
}

func TestProviderHangsUp(t *testing.T) {
	orders := memory.NewOrders(map[int]refunds.Order{1: {Paid: 40}})
	hangup := errors.New("provider hung up")
	tell := &notifier{}

	err := refunds.New(orders, &payments{err: hangup}, tell).Refund(t.Context(), 1, 40)

	if !errors.Is(err, hangup) {
		t.Fatalf("got %v, want the provider's error", err)
	}
	if orders.Refunded(1) != 0 || len(tell.told) != 0 {
		t.Fatalf("recorded $%d and told %v, but no money moved", orders.Refunded(1), tell.told)
	}
}
