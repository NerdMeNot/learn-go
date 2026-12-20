// Package user knows about the shop's customers.
package user

import "example/order"

// User is a customer.
type User struct {
	ID   int
	Name string
}

// Orders returns the user's orders.
func (u User) Orders() []order.Order { return order.ForBuyer(u.ID) }
