// The same idea as app, with Postgres in the middle instead of memory. Ada's signup
// commits and Bob's rolls back, both before any worker exists. Then the worker starts.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	wmsql "github.com/ThreeDotsLabs/watermill-sql/v4/pkg/sql"
	"github.com/ThreeDotsLabs/watermill/message"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type SignedUp struct {
	Email string `json:"email"`
}

// signup is the message body. The default Postgres table keeps payloads as JSON.
func signup(email string) []byte {
	payload, err := json.Marshal(SignedUp{Email: email})
	if err != nil {
		log.Fatal(err)
	}
	return payload
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	logger := watermill.NopLogger{}
	schema := wmsql.DefaultPostgreSQLSchema{}

	// Ada signs up. This publisher writes straight to the database.
	publisher, err := wmsql.NewPublisher(wmsql.BeginnerFromStdSQL(db), wmsql.PublisherConfig{
		SchemaAdapter:        schema,
		AutoInitializeSchema: true,
	}, logger)
	if err != nil {
		log.Fatal(err)
	}
	if err := publisher.Publish("signups", message.NewMessage(watermill.NewUUID(), signup("ada@example.com"))); err != nil {
		log.Fatal(err)
	}
	fmt.Println("ada signed up")

	// Bob signs up inside a transaction, and then his card is declined.
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	txPublisher, err := wmsql.NewPublisher(wmsql.TxFromStdSQL(tx), wmsql.PublisherConfig{SchemaAdapter: schema}, logger)
	if err != nil {
		log.Fatal(err)
	}
	if err := txPublisher.Publish("signups", message.NewMessage(watermill.NewUUID(), signup("bob@example.com"))); err != nil {
		log.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("bob's card was declined, rolled back")

	// Only now does a worker exist.
	fmt.Println("starting the worker")
	subscriber, err := wmsql.NewSubscriber(wmsql.BeginnerFromStdSQL(db), wmsql.SubscriberConfig{
		SchemaAdapter:    schema,
		OffsetsAdapter:   wmsql.DefaultPostgreSQLOffsetsAdapter{},
		InitializeSchema: true,
		PollInterval:     100 * time.Millisecond,
	}, logger)
	if err != nil {
		log.Fatal(err)
	}

	router := message.NewDefaultRouter(logger)
	router.AddConsumerHandler("send_welcome", "signups", subscriber, func(msg *message.Message) error {
		var event SignedUp
		if err := json.Unmarshal(msg.Payload, &event); err != nil {
			return err
		}
		fmt.Println("handler: emailing", event.Email)
		return nil
	})
	go func() { _ = router.Run(ctx) }()
	<-router.Running()

	time.Sleep(2 * time.Second)
	_ = router.Close()
}
