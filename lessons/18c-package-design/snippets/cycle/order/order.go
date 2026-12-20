// Package order knows about orders.
package order

import "example/user"

// Order is one order, with the user who placed it.
type Order struct {
	ID    int
	Buyer user.User
}

// ForBuyer returns the orders a user placed.
func ForBuyer(id int) []Order {
	return []Order{{ID: 7, Buyer: user.User{ID: id}}}
}
