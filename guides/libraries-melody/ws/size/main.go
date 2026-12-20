// The same 600 byte message sent to melody twice: with the default settings,
// then with MaxMessageSize raised.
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
	fmt.Println("default settings:")
	try(func(m *melody.Melody) {})

	fmt.Println("\nwith MaxMessageSize = 64 KiB:")
	try(func(m *melody.Melody) { m.Config.MaxMessageSize = 64 * 1024 })
}

func try(configure func(*melody.Melody)) {
	m := melody.New()
	configure(m)
	errs := make(chan error, 1)
	m.HandleMessage(func(s *melody.Session, msg []byte) {
		fmt.Printf("server got %d bytes\n", len(msg))
		s.Write([]byte("ok"))
	})
	m.HandleError(func(s *melody.Session, err error) {
		select {
		case errs <- err:
		default:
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

	for _, n := range []int{100, 600} {
		c.WriteMessage(websocket.TextMessage, []byte(strings.Repeat("x", n)))
		c.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, reply, err := c.ReadMessage()
		if err != nil {
			fmt.Printf("client sent %d bytes, then: %v\n", n, err)
			select {
			case e := <-errs:
				fmt.Printf("HandleError was called with: %v\n", e)
			case <-time.After(2 * time.Second):
				fmt.Println("HandleError was never called")
			}
			return
		}
		fmt.Printf("client sent %d bytes, reply %q\n", n, reply)
	}
}
