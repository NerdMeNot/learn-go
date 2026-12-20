// Publish first, subscribe second. Run once with the default gochannel and once with
// Persistent: true.
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/pubsub/gochannel"
)

func run(name string, config gochannel.Config) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pubsub := gochannel.NewGoChannel(config, watermill.NopLogger{})

	// The welcome email job is published while nobody is listening yet.
	if err := pubsub.Publish("welcome", message.NewMessage(watermill.NewUUID(), []byte("ada@example.com"))); err != nil {
		log.Fatal(err)
	}

	// Now the worker starts.
	messages, err := pubsub.Subscribe(ctx, "welcome")
	if err != nil {
		log.Fatal(err)
	}

	select {
	case msg := <-messages:
		fmt.Printf("%s: the worker got %s\n", name, msg.Payload)
		msg.Ack()
	case <-time.After(time.Second):
		fmt.Printf("%s: nothing arrived after one second\n", name)
	}
}

func main() {
	run("default", gochannel.Config{})
	run("persistent", gochannel.Config{Persistent: true})
}
