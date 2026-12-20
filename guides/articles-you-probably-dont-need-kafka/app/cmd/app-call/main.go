// Version 1: the email is a function call.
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
		return kit.SendWelcome(email)
	})
}
