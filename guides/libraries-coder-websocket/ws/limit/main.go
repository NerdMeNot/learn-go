package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/coder/websocket"
)

func main() {
	// The server pushes one 40,000 byte snapshot to whoever connects.
	snapshot := []byte(strings.Repeat("x", 40000))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		ctx := c.CloseRead(context.Background())
		if err := c.Write(ctx, websocket.MessageText, snapshot); err != nil {
			return
		}
		<-ctx.Done()
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for _, limit := range []int64{0, 64 * 1024} {
		c, _, err := websocket.Dial(ctx, srv.URL, nil)
		if err != nil {
			panic(err)
		}
		label := "default"
		if limit > 0 {
			c.SetReadLimit(limit)
			label = fmt.Sprint(limit)
		}
		_, msg, err := c.Read(ctx)
		if err != nil {
			fmt.Printf("limit %-8s read failed: %v\n", label, err)
			fmt.Printf("                   ErrMessageTooBig: %v\n", errors.Is(err, websocket.ErrMessageTooBig))
		} else {
			fmt.Printf("limit %-8s read %d bytes\n", label, len(msg))
		}
		c.CloseNow()
	}
}
