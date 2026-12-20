package main

import (
	"context"
	"fmt"
	"log"
	"slices"
	"sync"

	"cloud.google.com/go/pubsub/v2"
	"cloud.google.com/go/pubsub/v2/apiv1/pubsubpb"
	"cloud.google.com/go/pubsub/v2/pstest"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// pstest is a fake Pub/Sub server that ships inside the library.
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
	sub := "projects/demo/subscriptions/invoices-mailer"
	if _, err := client.TopicAdminClient.CreateTopic(ctx, &pubsubpb.Topic{Name: topic}); err != nil {
		log.Fatal(err)
	}
	if _, err := client.SubscriptionAdminClient.CreateSubscription(ctx, &pubsubpb.Subscription{Name: sub, Topic: topic}); err != nil {
		log.Fatal(err)
	}

	publisher := client.Publisher(topic)
	var results []*pubsub.PublishResult
	for _, n := range []string{"1001", "1002", "1003"} {
		results = append(results, publisher.Publish(ctx, &pubsub.Message{
			Data:       []byte("invoice " + n),
			Attributes: map[string]string{"currency": "EUR"},
		}))
	}
	for _, r := range results {
		id, err := r.Get(ctx)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("published, server gave it id", id)
	}
	publisher.Stop()

	var mu sync.Mutex
	var got []string
	err = client.Subscriber(sub).Receive(ctx, func(ctx context.Context, m *pubsub.Message) {
		mu.Lock()
		defer mu.Unlock()
		got = append(got, fmt.Sprintf("%s (%s)", m.Data, m.Attributes["currency"]))
		m.Ack()
		if len(got) == 3 {
			cancel()
		}
	})
	if err != nil {
		log.Fatal(err)
	}
	slices.Sort(got)
	for _, g := range got {
		fmt.Println("received:", g)
	}
}
