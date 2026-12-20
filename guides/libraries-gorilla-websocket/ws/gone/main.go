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

// pushOnly sends an update every 20ms and never reads from the connection.
func pushOnly(done chan<- string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		sent := 0
		for {
			if err := conn.WriteMessage(websocket.TextMessage, []byte("update")); err != nil {
				done <- fmt.Sprintf("write failed after %d updates: %v", sent, err)
				return
			}
			sent++
			time.Sleep(20 * time.Millisecond)
		}
	}
}

// pushAndRead does the same, with a goroutine that does nothing but read.
func pushAndRead(done chan<- string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		gone := make(chan error, 1)
		go func() {
			for {
				if _, _, err := conn.ReadMessage(); err != nil {
					gone <- err
					return
				}
			}
		}()
		sent := 0
		for {
			select {
			case err := <-gone:
				done <- fmt.Sprintf("reader saw: %v", err)
				return
			case <-time.After(20 * time.Millisecond):
				conn.WriteMessage(websocket.TextMessage, []byte("update"))
				sent++
			}
		}
	}
}

// visit connects, reads two updates and leaves politely, with a close message.
func visit(h func(chan<- string) http.HandlerFunc) {
	done := make(chan string, 1)
	srv := httptest.NewServer(h(done))
	defer srv.Close()

	url := "ws" + strings.TrimPrefix(srv.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		fmt.Println("dial:", err)
		return
	}
	conn.ReadMessage()
	conn.ReadMessage()
	conn.WriteControl(websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseNormalClosure, "bye"),
		time.Now().Add(time.Second))
	conn.Close()

	select {
	case msg := <-done:
		fmt.Println("server:", msg)
	case <-time.After(3 * time.Second):
		fmt.Println("server: still pushing 3 seconds later")
	}
}

func main() {
	fmt.Println("the client says goodbye. server that only pushes:")
	visit(pushOnly)
	fmt.Println("the client says goodbye. server with a reading goroutine:")
	visit(pushAndRead)
}
