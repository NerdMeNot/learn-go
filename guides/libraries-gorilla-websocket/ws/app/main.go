package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

type update struct {
	Item  string `json:"item"`
	Price int    `json:"price"`
}

var upgrader = websocket.Upgrader{}

// prices is an ordinary http.HandlerFunc. Upgrade turns the request into a
// WebSocket, and from then on we push whenever we like.
func prices(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return // Upgrade has already answered the client with an HTTP error
	}
	defer conn.Close()

	for _, p := range []int{100, 104, 99} {
		conn.WriteJSON(update{Item: "coffee", Price: p})
		time.Sleep(10 * time.Millisecond)
	}
	conn.WriteMessage(websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseNormalClosure, "that's all for today"))
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(prices))
	defer srv.Close()

	// What a browser's `new WebSocket(url)` does, written in Go.
	url := "ws" + strings.TrimPrefix(srv.URL, "http")
	conn, resp, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		fmt.Println("dial:", err)
		return
	}
	defer conn.Close()
	fmt.Println("handshake:", resp.Status)

	for {
		var u update
		conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		if err := conn.ReadJSON(&u); err != nil {
			fmt.Println("read:", err)
			break
		}
		fmt.Printf("got %s at %d\n", u.Item, u.Price)
	}

	// The same address, asked for in the ordinary way.
	plain, err := http.Get(srv.URL)
	if err != nil {
		fmt.Println("get:", err)
		return
	}
	defer plain.Body.Close()
	body, _ := io.ReadAll(plain.Body)
	fmt.Printf("plain GET: %s: %s", plain.Status, body)
}
