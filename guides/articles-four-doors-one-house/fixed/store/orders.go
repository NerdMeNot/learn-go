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
	// _txlock=immediate: a transaction takes the write lock when it begins,
	// so a second one waits at BeginTx until the first has finished.
	db, err := sql.Open("sqlite", path+"?_txlock=immediate&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	return &Orders{db: db}, nil
}

func (o *Orders) Close() error {
	return o.db.Close()
}

func (o *Orders) AddRefundIf(ctx context.Context, id, amount int, decide func(refunds.Order) error) error {
	tx, err := o.db.BeginTx(ctx, nil) // from here, it's just us
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var order refunds.Order
	err = tx.QueryRowContext(ctx, `
		SELECT paid, (SELECT coalesce(sum(amount), 0) FROM refunds WHERE order_id = orders.id)
		FROM orders WHERE id = ?`, id).Scan(&order.Paid, &order.Refunded)
	if errors.Is(err, sql.ErrNoRows) {
		return refunds.ErrNoOrder // say it in the core's words
	}
	if err != nil {
		return err
	}

	if err := decide(order); err != nil {
		return err // the core said no. the rollback above tidies up
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO refunds (order_id, amount) VALUES (?, ?)`, id, amount)
	if err != nil {
		return err
	}
	return tx.Commit()
}
