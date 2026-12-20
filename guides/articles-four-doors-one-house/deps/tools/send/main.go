// Puts one message on the refunds topic, the way the payments team's system would.
//
//	go run ./tools/send '{"order":1,"amount":400}'
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/twmb/franz-go/pkg/kgo"
)

func main() {
	client, err := kgo.NewClient(kgo.SeedBrokers("localhost:9092"))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	res := client.ProduceSync(context.Background(),
		&kgo.Record{Topic: "refunds", Value: []byte(os.Args[1])})
	if err := res.FirstErr(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("sent", os.Args[1])
}
