package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Loan struct {
	Book string    `bson:"book"`
	Due  time.Time `bson:"due"`
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(options.Client().ApplyURI("mongodb://127.0.0.1:27017"))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(ctx)

	loans := client.Database("shelf").Collection("loans")
	if err := loans.Drop(ctx); err != nil {
		log.Fatal(err)
	}

	paris := time.FixedZone("CET", 3600)
	due := time.Date(2026, 12, 24, 9, 30, 15, 123456789, paris)
	if _, err := loans.InsertOne(ctx, Loan{Book: "Dune", Due: due}); err != nil {
		log.Fatal(err)
	}

	var back Loan
	if err := loans.FindOne(ctx, bson.D{}).Decode(&back); err != nil {
		log.Fatal(err)
	}
	fmt.Println("stored:", due.Format(time.RFC3339Nano))
	fmt.Println("read:  ", back.Due.Format(time.RFC3339Nano))
	fmt.Println("==:", back.Due == due, " Equal:", back.Due.Equal(due))
}
