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

	books := client.Database("shelf").Collection("books3")
	if err := books.Drop(ctx); err != nil {
		log.Fatal(err)
	}
	if _, err := books.InsertOne(ctx, bson.D{{Key: "title", Value: "Dune"}, {Key: "copies", Value: 3}}); err != nil {
		log.Fatal(err)
	}

	// 1. An update document with no operator.
	_, err = books.UpdateOne(ctx, bson.D{{Key: "title", Value: "Dune"}}, bson.D{{Key: "copies", Value: 2}})
	fmt.Println("UpdateOne without $set:", err)

	// 2. A filter that matches nothing (note the typo).
	res, err := books.UpdateOne(ctx,
		bson.D{{Key: "title", Value: "dune"}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "copies", Value: 2}}}})
	fmt.Printf("UpdateOne, typo in filter: error %v, matched %d, modified %d\n", err, res.MatchedCount, res.ModifiedCount)

	// 3. The same update on a filter that matches.
	res, err = books.UpdateOne(ctx,
		bson.D{{Key: "title", Value: "Dune"}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "copies", Value: 2}}}})
	fmt.Printf("UpdateOne, right filter:   error %v, matched %d, modified %d\n", err, res.MatchedCount, res.ModifiedCount)
}
