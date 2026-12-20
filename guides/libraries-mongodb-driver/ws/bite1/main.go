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

// No bson tags anywhere.
type Member struct {
	ID   string
	Name string
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(options.Client().ApplyURI("mongodb://127.0.0.1:27017"))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(ctx)

	members := client.Database("shelf").Collection("members")
	if err := members.Drop(ctx); err != nil {
		log.Fatal(err)
	}
	if _, err := members.InsertOne(ctx, Member{ID: "m-17", Name: "Ada"}); err != nil {
		log.Fatal(err)
	}

	var raw bson.M
	if err := members.FindOne(ctx, bson.D{}).Decode(&raw); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("_id is a %T\n", raw["_id"])
	delete(raw, "_id")
	fmt.Println("the rest:", raw)

	err = members.FindOne(ctx, bson.D{{Key: "_id", Value: "m-17"}}).Err()
	fmt.Println("find by _id m-17:", err)
}
