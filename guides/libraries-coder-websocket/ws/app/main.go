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

type update struct {
	Step string `json:"step"`
	Pct  int    `json:"pct"`
}

func main() {
	left := make(chan struct{})

	// The server: push three updates, then wait for the browser to go away.
	feed := func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()

		ctx := c.CloseRead(context.Background())
		for _, u := range []update{{"checkout", 25}, {"build", 60}, {"deploy", 100}} {
			if err := wsjson.Write(ctx, c, u); err != nil {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		<-ctx.Done()
		fmt.Println("server: the browser left")
		close(left)
	}
	srv := httptest.NewServer(http.HandlerFunc(feed))
	defer srv.Close()

	// A Go client stands in for the browser's page.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	c, _, err := websocket.Dial(ctx, srv.URL, nil)
	if err != nil {
		panic(err)
	}
	defer c.CloseNow()

	for range 3 {
		var u update
		if err := wsjson.Read(ctx, c, &u); err != nil {
			panic(err)
		}
		fmt.Printf("page: %-8s %3d%%\n", u.Step, u.Pct)
	}
	c.Close(websocket.StatusNormalClosure, "bye")
	<-left
}
