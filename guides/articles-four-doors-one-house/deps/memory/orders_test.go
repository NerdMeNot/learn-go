package memory

import (
	"shop/orderstest"
	"shop/refunds"
	"testing"
)

func TestOrders(t *testing.T) {
	orderstest.Run(t, func(t *testing.T) refunds.Orders {
		return NewOrders(map[int]refunds.Order{1: {Paid: 40}})
	})
}
