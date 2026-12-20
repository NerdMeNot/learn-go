package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/centrifugal/centrifuge"
	client "github.com/centrifugal/centrifuge-go"
)

// newServer starts one Centrifuge node behind its own HTTP server, as if it
// were one of two copies of your app.
func newServer() (*centrifuge.Node, string, func()) {
	node, err := centrifuge.New(centrifuge.Config{})
	if err != nil {
		log.Fatal(err)
	}
	node.OnConnecting(func(ctx context.Context, e centrifuge.ConnectEvent) (centrifuge.ConnectReply, error) {
		return centrifuge.ConnectReply{Credentials: &centrifuge.Credentials{UserID: "anyone"}}, nil
	})
	node.OnConnect(func(c *centrifuge.Client) {
		c.OnSubscribe(func(e centrifuge.SubscribeEvent, cb centrifuge.SubscribeCallback) {
			cb(centrifuge.SubscribeReply{}, nil)
		})
	})
	if err := node.Run(); err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/ws", centrifuge.NewWebsocketHandler(node, centrifuge.WebsocketConfig{}))
	srv := httptest.NewServer(mux)
	return node, "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws", srv.Close
}

func main() {
	nodeA, _, stopA := newServer()
	defer stopA()
	nodeB, urlB, stopB := newServer()
	defer stopB()

	// The browser happens to be connected to B.
	c := client.NewJsonClient(urlB, client.Config{})
	sub, _ := c.NewSubscription("score")
	inbox := make(chan string, 10)
	sub.OnPublication(func(e client.PublicationEvent) { inbox <- string(e.Data) })
	subscribed := make(chan struct{})
	sub.OnSubscribed(func(client.SubscribedEvent) { close(subscribed) })
	_ = c.Connect()
	_ = sub.Subscribe()
	<-subscribed

	wait := func() string {
		select {
		case msg := <-inbox:
			return "got " + msg
		case <-time.After(2 * time.Second):
			return "nothing after 2 seconds"
		}
	}

	_, _ = nodeA.Publish("score", []byte(`{"home":1}`))
	fmt.Println("published on node A, client is on node B:", wait())

	_, _ = nodeB.Publish("score", []byte(`{"home":1}`))
	fmt.Println("published on node B, client is on node B:", wait())
	c.Close()
}
