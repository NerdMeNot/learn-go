// Package memory keeps orders in a map. It's the Orders adapter for tests,
// and for anyone who wants the rules without a database.
package memory

import (
	"context"
	"shop/refunds"
	"sync"
)

type Orders struct {
	mu     sync.Mutex
	orders map[int]refunds.Order
}

func NewOrders(orders map[int]refunds.Order) *Orders {
	return &Orders{orders: orders}
}

func (o *Orders) AddRefundIf(_ context.Context, id, amount int, decide func(refunds.Order) error) error {
	o.mu.Lock() // held until we're done, so nobody gets in between
	defer o.mu.Unlock()
	order, ok := o.orders[id]
	if !ok {
		return refunds.ErrNoOrder
	}
	if err := decide(order); err != nil {
		return err
	}
	order.Refunded += amount
	o.orders[id] = order
	return nil
}

// Refunded is for tests that want to look inside. It's not part of the port.
func (o *Orders) Refunded(id int) int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.orders[id].Refunded
}
