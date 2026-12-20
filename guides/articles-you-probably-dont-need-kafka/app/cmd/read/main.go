// read joins the signups topic under a name, prints whatever that name hasn't read
// yet, tells Kafka how far it got, and leaves.
//
//	read emails
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

func main() {
	name := os.Args[1]
	assigned := make(chan struct{}, 1)
	kafka, err := kgo.NewClient(
		kgo.SeedBrokers("localhost:9092"),
		kgo.ConsumerGroup(name), // who's reading
		kgo.ConsumeTopics("signups"),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()), // never been here? start at the beginning
		kgo.DisableAutoCommit(),
		kgo.OnPartitionsAssigned(func(context.Context, *kgo.Client, map[string][]int32) {
			select {
			case assigned <- struct{}{}:
			default:
			}
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer kafka.Close()

	select {
	case <-assigned:
	case <-time.After(30 * time.Second):
		log.Fatal("never got assigned a partition")
	}

	n := 0
	for {
		// wait up to 3 seconds for something new
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		fetches := kafka.PollFetches(ctx)
		cancel()
		if fetches.NumRecords() == 0 {
			break
		}
		fetches.EachRecord(func(r *kgo.Record) {
			fmt.Printf("%s read message %d  %s\n", name, r.Offset, r.Value)
			n++
		})
	}
	// this is the bookmark, and Kafka is the one who keeps it
	if err := kafka.CommitUncommittedOffsets(context.Background()); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s: %d new\n", name, n)
}
