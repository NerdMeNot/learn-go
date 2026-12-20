package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{}

// reader reads one message from whoever connects. limit 0 leaves the default.
func reader(limit int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		if limit > 0 {
			conn.SetReadLimit(limit)
		}
		_, msg, err := conn.ReadMessage()
		if err != nil {
			fmt.Println("server:", err)
			return
		}
		fmt.Printf("server: read %d bytes into memory\n", len(msg))
	}
}

func send(limit int64) {
	srv := httptest.NewServer(reader(limit))
	defer srv.Close()

	url := "ws" + strings.TrimPrefix(srv.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		fmt.Println("dial:", err)
		return
	}
	defer conn.Close()

	big := make([]byte, 10<<20) // 10 MiB
	conn.WriteMessage(websocket.BinaryMessage, big)

	// Wait for the server's answer: a close message, or the connection ending.
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	_, _, err = conn.ReadMessage()
	fmt.Println("client:", err)
}

func main() {
	fmt.Println("default Upgrader and Conn:")
	send(0)
	fmt.Println("after conn.SetReadLimit(4096):")
	send(4096)
}
