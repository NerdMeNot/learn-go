// A slow page, made reproducible: the session's write loop is held inside
// HandleSentMessage while the server broadcasts ten messages into a
// two-message buffer.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/olahol/melody"
)

func main() {
	m := melody.New()
	m.Config.MessageBufferSize = 2

	stuck := make(chan struct{})
	release := make(chan struct{})
	m.HandleSentMessage(func(s *melody.Session, msg []byte) {
		select {
		case stuck <- struct{}{}:
			<-release
		default:
		}
	})

	dropped := 0
	m.HandleError(func(s *melody.Session, err error) {
		if err == melody.ErrMessageBufferFull {
			dropped++
		}
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.HandleRequest(w, r)
	}))
	defer srv.Close()
	c, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		panic(err)
	}
	defer c.Close()
	for m.Len() != 1 {
		time.Sleep(5 * time.Millisecond)
	}

	failed := 0
	if m.Broadcast([]byte("m0")) != nil {
		failed++
	}
	<-stuck // the write loop has sent m0 and is now held
	for i := 1; i < 10; i++ {
		if m.Broadcast([]byte(fmt.Sprintf("m%d", i))) != nil {
			failed++
		}
	}
	close(release)

	var got []string
	for {
		c.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
		_, msg, err := c.ReadMessage()
		if err != nil {
			break
		}
		got = append(got, string(msg))
	}
	fmt.Println("Broadcast calls that returned an error:", failed)
	fmt.Println("messages dropped (ErrMessageBufferFull):", dropped)
	fmt.Println("the page received:", got)
}
