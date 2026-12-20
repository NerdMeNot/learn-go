// NATS with nats.go, against a NATS server embedded in the same program
// (github.com/nats-io/nats-server/v2). Publish and subscribe, a message nobody
// was subscribed to, request and reply, and a request nobody answers.
package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

func main() {
	ns, err := server.NewServer(&server.Options{Port: server.RANDOM_PORT, NoLog: true, NoSigs: true})
	if err != nil {
		panic(err)
	}
	go ns.Start()
	defer ns.Shutdown()
	if !ns.ReadyForConnections(5 * time.Second) {
		panic("nats-server did not start")
	}

	nc, err := nats.Connect(ns.ClientURL())
	if err != nil {
		panic(err)
	}
	defer nc.Close()

	// A message published before anyone subscribes is gone: no error, no queue.
	if err := nc.Publish("orders.created", []byte("order 1")); err != nil {
		panic(err)
	}

	got := make(chan string, 10)
	sub, err := nc.Subscribe("orders.*", func(m *nats.Msg) {
		got <- m.Subject + ": " + string(m.Data)
	})
	if err != nil {
		panic(err)
	}
	defer sub.Unsubscribe()
	nc.Publish("orders.created", []byte("order 2"))
	nc.Publish("orders.shipped", []byte("order 2"))
	nc.Flush()
	for range 2 {
		fmt.Println("received", <-got)
	}
	select {
	case m := <-got:
		fmt.Println("also received", m)
	case <-time.After(100 * time.Millisecond):
		fmt.Println("order 1 was never received")
	}

	// Request and reply: a responder on "greet", a caller waiting for one answer.
	nc.Subscribe("greet", func(m *nats.Msg) {
		m.Respond([]byte("Hello, " + string(m.Data)))
	})
	reply, err := nc.Request("greet", []byte("Ada"), time.Second)
	if err != nil {
		panic(err)
	}
	fmt.Println("reply:", string(reply.Data))

	_, err = nc.Request("nobody.home", []byte("hi"), time.Second)
	fmt.Println("request with no responder:", err, errors.Is(err, nats.ErrNoResponders))
}
