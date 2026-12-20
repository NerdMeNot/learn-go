// produce writes one message per argument to the signups topic.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/twmb/franz-go/pkg/kgo"
)

func main() {
	kafka, err := kgo.NewClient(kgo.SeedBrokers("localhost:9092"))
	if err != nil {
		log.Fatal(err)
	}
	defer kafka.Close()
	for _, email := range os.Args[1:] {
		rec := &kgo.Record{Topic: "signups", Value: []byte(email)}
		if err := kafka.ProduceSync(context.Background(), rec).FirstErr(); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("wrote message %d  %s\n", rec.Offset, email)
	}
}
