package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"shop/app"
	"shop/refunds"

	"github.com/twmb/franz-go/pkg/kgo"
)

func main() {
	svc, _, err := app.Open()
	if err != nil {
		log.Fatal(err)
	}

	client, err := kgo.NewClient(
		kgo.SeedBrokers("localhost:9092"),
		kgo.ConsumerGroup("shop"),
		kgo.ConsumeTopics("refunds"),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
		kgo.DisableAutoCommit(),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	fmt.Println("waiting for refunds")
	ctx := context.Background()
	for {
		fetches := client.PollFetches(ctx)
		if err := fetches.Err(); err != nil {
			log.Fatal(err)
		}
		for _, msg := range fetches.Records() {
			if err := handle(ctx, svc, msg.Value); err != nil {
				log.Fatal(err) // stop without committing, so we get this message again
			}
			if err := client.CommitRecords(ctx, msg); err != nil {
				log.Fatal(err)
			}
		}
	}
}

// handle returns nil when we're finished with a message, whether the answer
// was yes or no, and an error when we should try it again later.
func handle(ctx context.Context, svc *refunds.Service, msg []byte) error {
	var req struct{ Order, Amount int }
	if err := json.Unmarshal(msg, &req); err != nil {
		fmt.Printf("skipping %s: that's not a refund\n", msg)
		return nil
	}

	err := svc.Refund(ctx, req.Order, req.Amount)

	var tooMuch refunds.TooMuch
	switch {
	case err == nil:
		fmt.Printf("order %d: refunded $%d\n", req.Order, req.Amount)
	case errors.As(err, &tooMuch), errors.Is(err, refunds.ErrNoOrder), errors.Is(err, refunds.ErrNotPositive):
		// It's a no, and it'll still be a no in five minutes. Move on.
		fmt.Printf("order %d: %v. skipping\n", req.Order, err)
	default:
		return err // the database is down, or something. This one's worth retrying.
	}
	return nil
}
