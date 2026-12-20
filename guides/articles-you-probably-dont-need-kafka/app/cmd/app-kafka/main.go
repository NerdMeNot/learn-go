// The meeting's version: the user goes in Postgres, and the event goes to Kafka.
package main

import (
	"context"
	"log"

	"github.com/twmb/franz-go/pkg/kgo"

	"signups/kit"
)

func main() {
	db := kit.DB()
	kafka, err := kgo.NewClient(kgo.SeedBrokers("localhost:9092"))
	if err != nil {
		log.Fatal(err)
	}
	kit.Serve(func(ctx context.Context, email string) error {
		_, err := db.Exec(ctx, `INSERT INTO users (email) VALUES ($1)`, email)
		if err != nil {
			return err
		}

		kit.Die()

		event := &kgo.Record{Topic: "signups", Value: []byte(email)}
		return kafka.ProduceSync(ctx, event).FirstErr()
	})
}
