// A page from another site opens a WebSocket to a melody server. The browser
// sets the Origin header; a Go client can set it by hand.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/gorilla/websocket"
	"github.com/olahol/melody"
)

func main() {
	fmt.Println("melody.New() as it comes:")
	connect(melody.New())

	fmt.Println("\nwith m.Upgrader.CheckOrigin = nil:")
	m := melody.New()
	m.Upgrader.CheckOrigin = nil
	connect(m)
}

func connect(m *melody.Melody) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.HandleRequest(w, r)
	}))
	defer srv.Close()
	url := "ws" + strings.TrimPrefix(srv.URL, "http")

	for _, origin := range []string{"", srv.URL, "https://evil.example"} {
		header := http.Header{}
		label := "no Origin header"
		if origin != "" {
			header.Set("Origin", origin)
			label = "Origin: " + strings.Replace(origin, srv.URL, "(the server's own address)", 1)
		}
		c, resp, err := websocket.DefaultDialer.Dial(url, header)
		if err != nil {
			fmt.Printf("%-42s refused: %v (HTTP %d)\n", label, err, resp.StatusCode)
			continue
		}
		fmt.Printf("%-42s connected\n", label)
		c.Close()
	}
}
