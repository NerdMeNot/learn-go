// A handler that always fails on one message. First with no middleware, then with
// Retry and PoisonQueue.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync/atomic"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
	"github.com/ThreeDotsLabs/watermill/pubsub/gochannel"
)

// attempts counts how many times the handler has been called.
var attempts atomic.Int64

func resize(msg *message.Message) error {
	attempts.Add(1)
	if string(msg.Payload) == "corrupt.jpg" {
		return errors.New("not an image")
	}
	return nil
}

func newRouter(pubsub *gochannel.GoChannel, safe bool) *message.Router {
	router := message.NewDefaultRouter(watermill.NopLogger{})
	if safe {
		poison, err := middleware.PoisonQueue(pubsub, "poison")
		if err != nil {
			log.Fatal(err)
		}
		router.AddMiddleware(poison, middleware.Retry{
			MaxRetries:      3,
			InitialInterval: 10 * time.Millisecond,
			Multiplier:      2,
			MaxInterval:     time.Second,
		}.Middleware)
	}
	router.AddConsumerHandler("resize", "photos", pubsub, resize)
	return router
}

func run(safe bool) {
	attempts.Store(0)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pubsub := gochannel.NewGoChannel(gochannel.Config{}, watermill.NopLogger{})
	poisoned, err := pubsub.Subscribe(ctx, "poison")
	if err != nil {
		log.Fatal(err)
	}

	router := newRouter(pubsub, safe)
	go func() { _ = router.Run(ctx) }()
	<-router.Running()

	if err := pubsub.Publish("photos", message.NewMessage(watermill.NewUUID(), []byte("corrupt.jpg"))); err != nil {
		log.Fatal(err)
	}

	select {
	case msg := <-poisoned:
		msg.Ack()
		fmt.Printf("the message went to the poison queue: %s (%s)\n", msg.Payload, msg.Metadata.Get(middleware.ReasonForPoisonedKey))
	case <-time.After(time.Second):
		fmt.Println("one second later, nothing in the poison queue")
	}
	fmt.Println("times the handler was called:", attempts.Load())
	_ = router.Close()
}

func main() {
	fmt.Println("--- no middleware")
	run(false)
	fmt.Println("--- Retry and PoisonQueue")
	run(true)
}
