package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func main() {
	// A push-only server that never reads, and never calls CloseRead.
	stopped := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		for {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			err := wsjson.Write(ctx, c, "tick")
			cancel()
			if err != nil {
				fmt.Println("server: stopped pushing")
				close(stopped)
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	c, _, err := websocket.Dial(ctx, srv.URL, nil)
	if err != nil {
		panic(err)
	}
	defer c.CloseNow()

	var tick string
	if err := wsjson.Read(ctx, c, &tick); err != nil {
		panic(err)
	}
	fmt.Println("page got:", tick)

	start := time.Now()
	err = c.Close(websocket.StatusNormalClosure, "bye")
	fmt.Printf("page closed after %v: %v\n", time.Since(start).Round(time.Second), err)
	<-stopped
}
