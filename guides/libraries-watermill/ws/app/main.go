// Two people sign up. A handler sends each a welcome email, then announces it on another
// topic, where a second handler records it. Everything runs in memory (gochannel): there
// is no broker here.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/pubsub/gochannel"
)

type SignedUp struct {
	Email string `json:"email"`
}

type WelcomeSent struct {
	Email string `json:"email"`
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pubsub := gochannel.NewGoChannel(gochannel.Config{}, watermill.NopLogger{})
	router := message.NewDefaultRouter(watermill.NopLogger{})

	// Takes a message from "signups", returns messages for "welcomes".
	router.AddHandler("send_welcome", "signups", pubsub, "welcomes", pubsub,
		func(msg *message.Message) ([]*message.Message, error) {
			var event SignedUp
			if err := json.Unmarshal(msg.Payload, &event); err != nil {
				return nil, err
			}
			fmt.Println("handler: emailing", event.Email)

			payload, err := json.Marshal(WelcomeSent{Email: event.Email})
			if err != nil {
				return nil, err
			}
			return []*message.Message{message.NewMessage(watermill.NewUUID(), payload)}, nil
		})

	recorded := make(chan struct{})
	router.AddConsumerHandler("record", "welcomes", pubsub,
		func(msg *message.Message) error {
			var event WelcomeSent
			if err := json.Unmarshal(msg.Payload, &event); err != nil {
				return err
			}
			fmt.Println("handler: recorded the welcome for", event.Email)
			recorded <- struct{}{}
			return nil
		})

	go func() {
		if err := router.Run(ctx); err != nil {
			log.Fatal(err)
		}
	}()
	<-router.Running() // publishing before this would be too early

	for _, email := range []string{"ada@example.com", "bob@example.com"} {
		payload, err := json.Marshal(SignedUp{Email: email})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("signup:", email)
		if err := pubsub.Publish("signups", message.NewMessage(watermill.NewUUID(), payload)); err != nil {
			log.Fatal(err)
		}
		<-recorded
	}

	if err := router.Close(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("router closed")
}
