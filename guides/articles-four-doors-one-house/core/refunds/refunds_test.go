package refunds_test

import (
	"context"
	"errors"
	"shop/refunds"
	"testing"
)

// memory is somewhere to keep orders that is just a map.
type memory map[int]refunds.Order

func (m memory) Find(_ context.Context, id int) (refunds.Order, error) {
	order, ok := m[id]
	if !ok {
		return order, refunds.ErrNoOrder
	}
	return order, nil
}

func (m memory) AddRefund(_ context.Context, id, amount int) error {
	order := m[id]
	order.Refunded += amount
	m[id] = order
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
			svc := refunds.New(memory{1: {Paid: 40, Refunded: tt.refunded}})
			if err := svc.Refund(t.Context(), 1, tt.ask); !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}
