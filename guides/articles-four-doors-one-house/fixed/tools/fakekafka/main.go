// A stand-in for Kafka: kfake, from the franz-go project. It speaks the Kafka
// protocol and keeps everything in memory. It is a test double, not a broker.
package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/twmb/franz-go/pkg/kfake"
)

func main() {
	cluster, err := kfake.NewCluster(
		kfake.NumBrokers(1),
		kfake.Ports(9092),
		kfake.SeedTopics(1, "refunds"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer cluster.Close()
	fmt.Println("kfake listening on", cluster.ListenAddrs())

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop
}
