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

func main() {
	node, err := centrifuge.New(centrifuge.Config{})
	if err != nil {
		log.Fatal(err)
	}
	node.OnConnecting(func(ctx context.Context, e centrifuge.ConnectEvent) (centrifuge.ConnectReply, error) {
		return centrifuge.ConnectReply{Credentials: &centrifuge.Credentials{UserID: "ada"}}, nil
	})
	node.OnConnect(func(c *centrifuge.Client) {
		c.OnSubscribe(func(e centrifuge.SubscribeEvent, cb centrifuge.SubscribeCallback) {
			// Only the lobby is told to keep presence.
			opts := centrifuge.SubscribeOptions{EmitPresence: e.Channel == "lobby"}
			cb(centrifuge.SubscribeReply{Options: opts}, nil)
		})
	})
	if err := node.Run(); err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/ws", centrifuge.NewWebsocketHandler(node, centrifuge.WebsocketConfig{}))
	srv := httptest.NewServer(mux)
	defer srv.Close()

	// One client sits in both channels.
	c := client.NewJsonClient("ws"+strings.TrimPrefix(srv.URL, "http")+"/ws", client.Config{})
	var subscribed []chan struct{}
	for _, name := range []string{"lobby", "quiet"} {
		sub, _ := c.NewSubscription(name)
		done := make(chan struct{})
		subscribed = append(subscribed, done)
		sub.OnSubscribed(func(client.SubscribedEvent) { close(done) })
		_ = c.Connect()
		_ = sub.Subscribe()
	}
	for _, done := range subscribed {
		<-done
	}

	for _, name := range []string{"lobby", "quiet"} {
		res, err := node.Presence(name)
		fmt.Printf("%-5s presence: %d clients, err=%v\n", name, len(res.Presence), err)
	}

	// History is the same story: the publisher asks for it, per publication.
	_, _ = node.Publish("lobby", []byte(`"kept"`), centrifuge.WithHistory(10, time.Minute))
	_, _ = node.Publish("quiet", []byte(`"not kept"`))
	for _, name := range []string{"lobby", "quiet"} {
		res, err := node.History(name, centrifuge.WithLimit(10))
		fmt.Printf("%-5s history:  %d publications, err=%v\n", name, len(res.Publications), err)
	}
	c.Close()
}
