// Version 4: the email is a row in a table. This one has a bug in it.
package main

import (
	"context"

	"signups/kit"
)

func main() {
	db := kit.DB()
	kit.Serve(func(ctx context.Context, email string) error {
		_, err := db.Exec(ctx, `INSERT INTO users (email) VALUES ($1)`, email)
		if err != nil {
			return err
		}

		kit.Die()

		_, err = db.Exec(ctx, `INSERT INTO outbox (email) VALUES ($1)`, email)
		return err
	})
}
