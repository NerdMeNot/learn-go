// A fake Kafka cluster for the Kafka client programs on this page: kfake, from the
// franz-go repository, on 127.0.0.1:9092 with one topic, "orders", of one
// partition. It speaks the Kafka protocol, keeps everything in memory, and is a
// test double, not a Kafka broker.
package main

import (
	"fmt"
	"os"
	"os/signal"

	"github.com/twmb/franz-go/pkg/kfake"
)

func main() {
	cluster, err := kfake.NewCluster(
		kfake.NumBrokers(1),
		kfake.Ports(9092),
		kfake.SeedTopics(1, "orders"),
	)
	if err != nil {
		panic(err)
	}
	defer cluster.Close()
	fmt.Println("kfake listening on", cluster.ListenAddrs())

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop
}
