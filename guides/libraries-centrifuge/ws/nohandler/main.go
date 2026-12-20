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

// start runs a server whose connections are set up by setup, and returns
// the URL a client dials.
func start(node *centrifuge.Node, setup func(*centrifuge.Client)) (string, func()) {
	if setup != nil {
		node.OnConnect(setup)
	}
	if err := node.Run(); err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/ws", centrifuge.NewWebsocketHandler(node, centrifuge.WebsocketConfig{}))
	srv := httptest.NewServer(mux)
	return "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws", srv.Close
}

func accept(ctx context.Context, e centrifuge.ConnectEvent) (centrifuge.ConnectReply, error) {
	return centrifuge.ConnectReply{Credentials: &centrifuge.Credentials{UserID: "anyone"}}, nil
}

func main() {
	// 1. Nobody said who the user is.
	node, _ := centrifuge.New(centrifuge.Config{})
	url, stop := start(node, nil)
	c := client.NewJsonClient(url, client.Config{})
	gone := make(chan client.DisconnectedEvent, 1)
	c.OnDisconnected(func(e client.DisconnectedEvent) { gone <- e })
	_ = c.Connect()
	e := <-gone
	fmt.Printf("1. no credentials:    disconnected, code %d, %q\n", e.Code, e.Reason)
	c.Close()
	stop()

	// 2. A user, but no OnSubscribe handler.
	node, _ = centrifuge.New(centrifuge.Config{})
	node.OnConnecting(accept)
	url, stop = start(node, func(*centrifuge.Client) {})
	c = client.NewJsonClient(url, client.Config{})
	sub, _ := c.NewSubscription("score")
	failed := make(chan error, 1)
	sub.OnError(func(e client.SubscriptionErrorEvent) {
		select {
		case failed <- e.Error:
		default:
		}
	})
	_ = c.Connect()
	_ = sub.Subscribe()
	fmt.Println("2. no OnSubscribe:   ", <-failed)
	c.Close()
	stop()

	// 3. Subscribing works, but there is no OnPublish handler.
	node, _ = centrifuge.New(centrifuge.Config{})
	node.OnConnecting(accept)
	url, stop = start(node, func(c *centrifuge.Client) {
		c.OnSubscribe(func(e centrifuge.SubscribeEvent, cb centrifuge.SubscribeCallback) {
			cb(centrifuge.SubscribeReply{}, nil)
		})
	})
	c = client.NewJsonClient(url, client.Config{})
	sub, _ = c.NewSubscription("score")
	subscribed := make(chan struct{})
	sub.OnSubscribed(func(client.SubscribedEvent) { close(subscribed) })
	_ = c.Connect()
	_ = sub.Subscribe()
	<-subscribed
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := sub.Publish(ctx, []byte(`{"home":9}`))
	fmt.Println("3. no OnPublish:     ", err)
	c.Close()
	stop()
}
