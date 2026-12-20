// Version 6: the same transaction, plus a NOTIFY to wake the worker up.
package main

import (
	"context"

	"signups/kit"
)

func main() {
	db := kit.DB()
	kit.Serve(func(ctx context.Context, email string) error {
		tx, err := db.Begin(ctx)
		if err != nil {
			return err
		}
		defer tx.Rollback(ctx)

		_, err = tx.Exec(ctx, `INSERT INTO users (email) VALUES ($1)`, email)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO outbox (email) VALUES ($1)`, email)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `NOTIFY outbox`)
		if err != nil {
			return err
		}
		return tx.Commit(ctx)
	})
}
