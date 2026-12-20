// Package checkout uses package shop from outside.
package checkout

import "example/shop"

// Pay returns what an order costs after the discount.
func Pay(o *shop.Order) int {
	o.total -= shop.discount(o.total)
	return o.Total()
}
