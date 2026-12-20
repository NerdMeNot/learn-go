// Package shop keeps orders. Only the names with a capital letter are its API.
package shop

// Order is an order. Callers can read and set ID; total is the package's own.
type Order struct {
	ID    int
	total int
}

// Add adds an item's price to the order.
func (o *Order) Add(price int) { o.total += price }

// Total returns what the order costs.
func (o *Order) Total() int { return o.total }

// discount is a helper for this package only.
func discount(total int) int { return total / 10 }
