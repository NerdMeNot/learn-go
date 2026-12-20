package main

import (
	"context"
	"fmt"

	"cloud.google.com/go/pubsub/v2"
	"cloud.google.com/go/storage"
)

func main() {
	ctx := context.Background()

	_, err := storage.NewClient(ctx)
	fmt.Println("storage.NewClient:", err)

	_, err = pubsub.NewClient(ctx, "demo")
	fmt.Println("pubsub.NewClient: ", err)
}
