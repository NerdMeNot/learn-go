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

func (o *Orders) Find(_ context.Context, id int) (refunds.Order, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	order, ok := o.orders[id]
	if !ok {
		return order, refunds.ErrNoOrder
	}
	return order, nil
}

func (o *Orders) AddRefund(_ context.Context, id, amount int) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	order := o.orders[id]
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
