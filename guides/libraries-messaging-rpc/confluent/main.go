// confluent-kafka-go, producing to and consuming from the "orders" topic on
// 127.0.0.1:9092. It wraps librdkafka, the C client, so it builds only with cgo.
package main

import (
	"fmt"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

func main() {
	_, version := kafka.LibraryVersion()
	fmt.Println("librdkafka", version)

	p, err := kafka.NewProducer(&kafka.ConfigMap{
		"bootstrap.servers": "127.0.0.1:9092",
		"log_level":         4, // warnings and worse: hide librdkafka's informational lines
	})
	if err != nil {
		panic(err)
	}
	defer p.Close()
	topic := "orders"
	for i := 1; i <= 3; i++ {
		err := p.Produce(&kafka.Message{
			TopicPartition: kafka.TopicPartition{Topic: &topic, Partition: kafka.PartitionAny},
			Key:            []byte("customer-7"),
			Value:          fmt.Appendf(nil, "order %d", i),
		}, nil)
		if err != nil {
			panic(err)
		}
	}
	// Produce only queues the message; delivery reports arrive on p.Events().
	for range 3 {
		m := (<-p.Events()).(*kafka.Message)
		fmt.Printf("produced %s at partition %d offset %v, err %v\n", m.Value, m.TopicPartition.Partition, m.TopicPartition.Offset, m.TopicPartition.Error)
	}

	c, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers": "127.0.0.1:9092",
		"group.id":          "page",
		"auto.offset.reset": "earliest",
		"log_level":         4,
	})
	if err != nil {
		panic(err)
	}
	defer c.Close()
	if err := c.Assign([]kafka.TopicPartition{{Topic: &topic, Partition: 0, Offset: kafka.OffsetBeginning}}); err != nil {
		panic(err)
	}
	for range 3 {
		m, err := c.ReadMessage(10 * time.Second)
		if err != nil {
			panic(err)
		}
		fmt.Printf("consumed %s (key %s) offset %v\n", m.Value, m.Key, m.TopicPartition.Offset)
	}
}
