// Version 3: the email goes on a buffered channel, and one goroutine works through it.
package main

import (
	"context"
	"time"

	"signups/kit"
)

func main() {
	db := kit.DB()

	todo := make(chan string, 10)
	go func() {
		for email := range todo {
			for kit.SendWelcome(email) != nil {
				time.Sleep(time.Second) // provider's down? try again in a second
			}
		}
	}()

	kit.Serve(func(ctx context.Context, email string) error {
		_, err := db.Exec(ctx, `INSERT INTO users (email) VALUES ($1)`, email)
		if err != nil {
			return err
		}
		todo <- email
		return nil
	})
}
