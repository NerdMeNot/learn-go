// Package app plugs the adapters into the rules. It's the one place that
// knows which database, which payments provider and which notifier we use.
package app

import (
	"shop/notify"
	"shop/payments"
	"shop/refunds"
	"shop/store"
)

// Open returns the refund rules, wired up to the real things, and a function
// that closes them again.
func Open() (*refunds.Service, func() error, error) {
	orders, err := store.Open("shop.db")
	if err != nil {
		return nil, nil, err
	}
	svc := refunds.New(orders, payments.New("payouts.log"), notify.New("notifications.log"))
	return svc, orders.Close, nil
}
