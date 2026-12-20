// Package order knows about orders, and so about the users who place them.
package order

import "example/user"

// Order is one order, with the user who placed it.
type Order struct {
	ID    int
	Buyer user.User
}

// ForBuyer returns the orders a user placed: the function that was a method
// on User now lives in the package that depends on both.
func ForBuyer(u user.User) []Order {
	return []Order{{ID: 7, Buyer: u}}
}
