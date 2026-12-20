package main

import (
	"context"
	"fmt"
	"log"

	"cloud.google.com/go/pubsub/v2"
	"cloud.google.com/go/pubsub/v2/apiv1/pubsubpb"
	"cloud.google.com/go/pubsub/v2/pstest"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	ctx := context.Background()
	srv := pstest.NewServer()
	defer srv.Close()
	conn, err := grpc.NewClient(srv.Addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	client, err := pubsub.NewClient(ctx, "demo", option.WithGRPCConn(conn))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	topic := "projects/demo/topics/invoices"
	if _, err := client.TopicAdminClient.CreateTopic(ctx, &pubsubpb.Topic{Name: topic}); err != nil {
		log.Fatal(err)
	}

	publisher := client.Publisher(topic)
	publisher.Publish(ctx, &pubsub.Message{Data: []byte("invoice 1001")})
	// A program that ends here has published nothing.
	fmt.Println("after Publish returned, the server holds", len(srv.Messages()), "messages")

	publisher.Stop()
	fmt.Println("after Stop, the server holds", len(srv.Messages()), "messages")
}
