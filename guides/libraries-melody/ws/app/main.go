// A tiny chat room with melody. The server and both "browsers" live in one
// program: each browser is a Go WebSocket client.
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

	// Runs once for every page that connects. The name comes from ?name=...
	m.HandleConnect(func(s *melody.Session) {
		name, _ := s.Get("name")
		m.BroadcastOthers([]byte(fmt.Sprintf("%s joined", name)), s)
	})
	m.HandleMessage(func(s *melody.Session, msg []byte) {
		name, _ := s.Get("name")
		m.Broadcast([]byte(fmt.Sprintf("%s: %s", name, msg)))
	})
	m.HandleDisconnect(func(s *melody.Session) {
		name, _ := s.Get("name")
		m.Broadcast([]byte(fmt.Sprintf("%s left", name)))
	})

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		keys := map[string]any{"name": r.URL.Query().Get("name")}
		m.HandleRequestWithKeys(w, r, keys)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	alice := dial(srv.URL, "alice")
	waitFor(m, 1)
	bob := dial(srv.URL, "bob")
	waitFor(m, 2)

	show("alice", alice)
	bob.WriteMessage(websocket.TextMessage, []byte("hello!"))
	show("alice", alice)
	show("bob", bob)

	alice.Close()
	show("bob", bob)
}

func dial(base, name string) *websocket.Conn {
	url := "ws" + strings.TrimPrefix(base, "http") + "/ws?name=" + name
	c, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		panic(err)
	}
	return c
}

// waitFor blocks until n pages are connected, so the example prints in a fixed order.
func waitFor(m *melody.Melody, n int) {
	for m.Len() != n {
		time.Sleep(5 * time.Millisecond)
	}
}

func show(who string, c *websocket.Conn) {
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, msg, err := c.ReadMessage()
	if err != nil {
		fmt.Printf("%-5s read error: %v\n", who, err)
		return
	}
	fmt.Printf("%-5s sees %q\n", who, msg)
}
