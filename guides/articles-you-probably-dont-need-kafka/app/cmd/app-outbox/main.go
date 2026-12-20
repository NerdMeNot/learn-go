// Version 5: the user and the row in the outbox, in one transaction.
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

		kit.Die()

		_, err = tx.Exec(ctx, `INSERT INTO outbox (email) VALUES ($1)`, email)
		if err != nil {
			return err
		}
		return tx.Commit(ctx)
	})
}
