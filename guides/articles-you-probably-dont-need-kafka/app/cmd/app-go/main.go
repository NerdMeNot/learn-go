// Version 2: the email is a goroutine.
package main

import (
	"context"
	"time"

	"signups/kit"
)

func main() {
	db := kit.DB()
	kit.Serve(func(ctx context.Context, email string) error {
		_, err := db.Exec(ctx, `INSERT INTO users (email) VALUES ($1)`, email)
		if err != nil {
			return err
		}
		go func() {
			for kit.SendWelcome(email) != nil {
				time.Sleep(time.Second) // provider's down? try again in a second
			}
		}()
		return nil
	})
}
