// Package store keeps orders and refunds in SQLite.
package store

import (
	"context"
	"database/sql"
	"errors"
	"shop/refunds"

	_ "modernc.org/sqlite"
)

type Orders struct {
	db *sql.DB
}

func Open(path string) (*Orders, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	return &Orders{db: db}, nil
}

func (o *Orders) Close() error {
	return o.db.Close()
}

func (o *Orders) Find(ctx context.Context, id int) (refunds.Order, error) {
	var order refunds.Order
	err := o.db.QueryRowContext(ctx, `
		SELECT paid, (SELECT coalesce(sum(amount), 0) FROM refunds WHERE order_id = orders.id)
		FROM orders WHERE id = ?`, id).Scan(&order.Paid, &order.Refunded)
	if errors.Is(err, sql.ErrNoRows) {
		return order, refunds.ErrNoOrder // say it in the core's words
	}
	return order, err
}

func (o *Orders) AddRefund(ctx context.Context, id, amount int) error {
	_, err := o.db.ExecContext(ctx,
		`INSERT INTO refunds (order_id, amount) VALUES (?, ?)`, id, amount)
	return err
}
