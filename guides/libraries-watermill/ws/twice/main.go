// The handler sends an email and then saves a note that it did. Saving fails the first
// time, so Retry runs the whole handler again. Run once as written, once with a guard
// keyed on an ID we put in the message's metadata.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
	"github.com/ThreeDotsLabs/watermill/pubsub/gochannel"
)

// flaky stands in for a database that fails on its first call.
type flaky struct {
	mu    sync.Mutex
	calls int
}

func (f *flaky) save() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.calls == 1 {
		return errors.New("connection reset")
	}
	return nil
}

func run(guarded bool) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pubsub := gochannel.NewGoChannel(gochannel.Config{}, watermill.NopLogger{})
	router := message.NewDefaultRouter(watermill.NopLogger{})
	router.AddMiddleware(middleware.Retry{
		MaxRetries:      3,
		InitialInterval: 10 * time.Millisecond,
		Multiplier:      2,
		MaxInterval:     time.Second,
	}.Middleware)

	db := &flaky{}
	sent := map[string]bool{} // signup IDs we already emailed for
	done := make(chan struct{})

	router.AddConsumerHandler("welcome", "signups", pubsub, func(msg *message.Message) error {
		id := msg.Metadata.Get("signup_id")
		if guarded && sent[id] {
			fmt.Println("already emailed for signup", id, "- skipping")
		} else {
			fmt.Println("email sent to", string(msg.Payload))
			sent[id] = true
		}
		if err := db.save(); err != nil {
			fmt.Println("saving failed:", err)
			return err
		}
		close(done)
		return nil
	})

	go func() { _ = router.Run(ctx) }()
	<-router.Running()

	msg := message.NewMessage(watermill.NewUUID(), []byte("ada@example.com"))
	msg.Metadata.Set("signup_id", "42")
	if err := pubsub.Publish("signups", msg); err != nil {
		log.Fatal(err)
	}
	<-done
	_ = router.Close()
}

func main() {
	fmt.Println("--- as written")
	run(false)
	fmt.Println("--- with a guard")
	run(true)
}
