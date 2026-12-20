// franz-go, producing to and consuming from the "orders" topic on 127.0.0.1:9092
// (on this page, kfake: a fake Kafka cluster started before this program).
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

func main() {
	client, err := kgo.NewClient(
		kgo.SeedBrokers("127.0.0.1:9092"),
		kgo.ConsumeTopics("orders"),
	)
	if err != nil {
		panic(err)
	}
	defer client.Close()
	ctx := context.Background()

	for i := 1; i <= 3; i++ {
		rec := &kgo.Record{Topic: "orders", Key: []byte("customer-7"), Value: fmt.Appendf(nil, "order %d", i)}
		if err := client.ProduceSync(ctx, rec).FirstErr(); err != nil {
			panic(err)
		}
		fmt.Printf("produced %s at partition %d offset %d\n", rec.Value, rec.Partition, rec.Offset)
	}

	seen := 0
	for seen < 3 {
		fetches := client.PollFetches(ctx)
		if errs := fetches.Errors(); len(errs) > 0 {
			panic(fmt.Sprint(errs))
		}
		fetches.EachRecord(func(r *kgo.Record) {
			fmt.Printf("consumed %s (key %s) offset %d\n", r.Value, r.Key, r.Offset)
			seen++
		})
	}

	// A topic that does not exist: the producer retries until the context ends.
	short, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	err = client.ProduceSync(short, &kgo.Record{Topic: "invoices", Value: []byte("x")}).FirstErr()
	fmt.Println("produce to a missing topic:", err)
}
