package main

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func main() {
	// Nothing is listening on port 1.
	client, err := mongo.Connect(options.Client().ApplyURI("mongodb://127.0.0.1:1"))
	fmt.Println("Connect error:", err)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	start := time.Now()
	err = client.Ping(ctx, nil)
	fmt.Println("Ping error:", err)
	fmt.Println("gave up after about", time.Since(start).Round(time.Second))
}
