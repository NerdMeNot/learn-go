// segmentio/kafka-go, producing to and consuming from the "orders" topic on
// 127.0.0.1:9092 (on this page, kfake: a fake Kafka cluster started before this
// program).
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
)

func main() {
	ctx := context.Background()

	w := &kafka.Writer{
		Addr:     kafka.TCP("127.0.0.1:9092"),
		Topic:    "orders",
		Balancer: &kafka.Hash{},
	}
	defer w.Close()
	start := time.Now()
	for i := 1; i <= 3; i++ {
		err := w.WriteMessages(ctx, kafka.Message{Key: []byte("customer-7"), Value: fmt.Appendf(nil, "order %d", i)})
		if err != nil {
			panic(err)
		}
		fmt.Printf("produced order %d\n", i)
	}
	fmt.Println("three writes took", time.Since(start).Round(100*time.Millisecond))

	// The same three writes with a 10ms BatchTimeout instead of the default second.
	fast := &kafka.Writer{Addr: kafka.TCP("127.0.0.1:9092"), Topic: "orders", BatchTimeout: 10 * time.Millisecond}
	defer fast.Close()
	start = time.Now()
	for i := 4; i <= 6; i++ {
		if err := fast.WriteMessages(ctx, kafka.Message{Value: fmt.Appendf(nil, "order %d", i)}); err != nil {
			panic(err)
		}
	}
	fmt.Println("three writes with BatchTimeout 10ms took", time.Since(start).Round(100*time.Millisecond))

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:   []string{"127.0.0.1:9092"},
		Topic:     "orders",
		Partition: 0,
		MaxWait:   100 * time.Millisecond,
	})
	defer r.Close()
	for range 3 {
		m, err := r.ReadMessage(ctx)
		if err != nil {
			panic(err)
		}
		fmt.Printf("consumed %s (key %s) offset %d\n", m.Value, m.Key, m.Offset)
	}

	short, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	missing := &kafka.Writer{Addr: kafka.TCP("127.0.0.1:9092"), Topic: "invoices"}
	defer missing.Close()
	err := missing.WriteMessages(short, kafka.Message{Value: []byte("x")})
	fmt.Println("produce to a missing topic:", err)
}
