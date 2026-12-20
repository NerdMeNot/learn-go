package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/coder/websocket"
)

func main() {
	// The server has news, but only after 300ms.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		ctx := c.CloseRead(context.Background())
		select {
		case <-time.After(300 * time.Millisecond):
			c.Write(ctx, websocket.MessageText, []byte("news"))
		case <-ctx.Done():
		}
		<-ctx.Done()
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	c, _, err := websocket.Dial(ctx, srv.URL, nil)
	if err != nil {
		panic(err)
	}
	defer c.CloseNow()

	// "Wait up to 100ms for a message, and if there isn't one, try again."
	for attempt := 1; attempt <= 2; attempt++ {
		readCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
		_, msg, err := c.Read(readCtx)
		cancel()
		if err != nil {
			fmt.Printf("attempt %d: %v\n", attempt, err)
			continue
		}
		fmt.Printf("attempt %d: %s\n", attempt, msg)
	}
}
