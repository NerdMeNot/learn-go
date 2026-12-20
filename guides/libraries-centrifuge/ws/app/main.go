package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/centrifugal/centrifuge"
	client "github.com/centrifugal/centrifuge-go"
)

func main() {
	// The server: a Node, a way to say who is connecting, and a WebSocket route.
	node, err := centrifuge.New(centrifuge.Config{})
	if err != nil {
		log.Fatal(err)
	}
	node.OnConnecting(func(ctx context.Context, e centrifuge.ConnectEvent) (centrifuge.ConnectReply, error) {
		return centrifuge.ConnectReply{
			Credentials: &centrifuge.Credentials{UserID: "anyone"},
		}, nil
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
	mux.Handle("/connection/websocket", centrifuge.NewWebsocketHandler(node, centrifuge.WebsocketConfig{}))
	srv := httptest.NewServer(mux)
	defer srv.Close()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/connection/websocket"

	// Two "browsers", here two Go clients, both listening to the channel "score".
	var inboxes []chan string
	for _, name := range []string{"ada", "bo"} {
		c := client.NewJsonClient(url, client.Config{})
		sub, err := c.NewSubscription("score")
		if err != nil {
			log.Fatal(err)
		}
		inbox := make(chan string, 10)
		inboxes = append(inboxes, inbox)
		sub.OnPublication(func(e client.PublicationEvent) {
			inbox <- string(e.Data)
		})
		subscribed := make(chan struct{})
		sub.OnSubscribed(func(client.SubscribedEvent) { close(subscribed) })
		if err := c.Connect(); err != nil {
			log.Fatal(err)
		}
		if err := sub.Subscribe(); err != nil {
			log.Fatal(err)
		}
		<-subscribed
		fmt.Println(name, "is listening")
	}

	// The server pushes. Nobody asked.
	for _, goal := range []string{`{"home":1,"away":0}`, `{"home":1,"away":1}`} {
		if _, err := node.Publish("score", []byte(goal)); err != nil {
			log.Fatal(err)
		}
	}
	for i, name := range []string{"ada", "bo"} {
		for range 2 {
			fmt.Println(name, "got", <-inboxes[i])
		}
	}
	_ = node.Shutdown(context.Background())
}
