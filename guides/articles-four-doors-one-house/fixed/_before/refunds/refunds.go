// Package refunds decides whether money can go back to a customer.
package refunds

import (
	"context"
	"errors"
	"fmt"
)

// Order is what we need to know about an order to refund it.
type Order struct {
	Paid     int // dollars the customer paid
	Refunded int // dollars we've already given back
}

// Orders is what this package needs from whoever stores the orders.
type Orders interface {
	Find(ctx context.Context, id int) (Order, error)
	AddRefund(ctx context.Context, id, amount int) error
}

// Payments is what this package needs from whoever moves the money.
type Payments interface {
	Pay(ctx context.Context, id, amount int) error
}

// Notifier is what this package needs from whoever tells the customer.
type Notifier interface {
	Notify(ctx context.Context, id int, message string) error
}

var (
	ErrNoOrder     = errors.New("no such order")
	ErrNotPositive = errors.New("a refund has to be more than $0")
)

// TooMuch means somebody asked for more money than is left on the order.
type TooMuch struct {
	Asked, Left int
}

func (e TooMuch) Error() string {
	return fmt.Sprintf("can't refund $%d: there's only $%d left on this order", e.Asked, e.Left)
}

type Service struct {
	orders   Orders
	payments Payments
	notifier Notifier
}

func New(orders Orders, payments Payments, notifier Notifier) *Service {
	return &Service{orders: orders, payments: payments, notifier: notifier}
}

// Refund gives amount dollars back on an order, if that's allowed.
func (s *Service) Refund(ctx context.Context, id, amount int) error {
	if amount <= 0 {
		return ErrNotPositive
	}
	order, err := s.orders.Find(ctx, id)
	if err != nil {
		return err
	}
	// Nobody, ever, gets back more than they paid. Not even in two goes.
	if left := order.Paid - order.Refunded; amount > left {
		return TooMuch{Asked: amount, Left: left}
	}
	if err := s.payments.Pay(ctx, id, amount); err != nil {
		return err
	}
	if err := s.orders.AddRefund(ctx, id, amount); err != nil {
		return err
	}
	// The money has gone, so a failure to say so mustn't undo it.
	_ = s.notifier.Notify(ctx, id, fmt.Sprintf("we've refunded $%d", amount))
	return nil
}
