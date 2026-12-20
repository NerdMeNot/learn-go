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

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(options.Client().ApplyURI("mongodb://127.0.0.1:27017"))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(ctx)

	c := client.Database("shelf").Collection("kinds")
	if err := c.Drop(ctx); err != nil {
		log.Fatal(err)
	}
	if _, err := c.InsertOne(ctx, bson.M{"small": 5, "big": 5_000_000_000, "ratio": 2.0}); err != nil {
		log.Fatal(err)
	}

	var back bson.M
	if err := c.FindOne(ctx, bson.D{}).Decode(&back); err != nil {
		log.Fatal(err)
	}
	for _, k := range []string{"small", "big", "ratio"} {
		fmt.Printf("%-5s %v (%T)\n", k, back[k], back[k])
	}
}
