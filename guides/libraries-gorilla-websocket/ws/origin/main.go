package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/gorilla/websocket"
)

func serve(u websocket.Upgrader) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := u.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		conn.Close()
	}))
}

// visit connects the way a browser would from a page at origin ("" means no
// Origin header, which is what curl and most Go clients send).
func visit(label string, srv *httptest.Server, origin string) {
	header := http.Header{}
	if origin != "" {
		header.Set("Origin", origin)
	}
	url := "ws" + strings.TrimPrefix(srv.URL, "http")
	conn, resp, err := websocket.DefaultDialer.Dial(url, header)
	if err != nil {
		fmt.Printf("%-34s %v\n", label, err)
		return
	}
	conn.Close()
	fmt.Printf("%-34s %s\n", label, resp.Status)
}

func main() {
	byDefault := serve(websocket.Upgrader{})
	defer byDefault.Close()

	anyone := serve(websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	})
	defer anyone.Close()

	allowed := map[string]bool{"https://shop.example": true}
	listed := serve(websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return allowed[r.Header.Get("Origin")] },
	})
	defer listed.Close()

	fmt.Println("default Upgrader")
	visit("  no Origin header", byDefault, "")
	visit("  page on the same host", byDefault, byDefault.URL)
	visit("  page on evil.example", byDefault, "https://evil.example")

	fmt.Println("CheckOrigin returns true")
	visit("  page on evil.example", anyone, "https://evil.example")

	fmt.Println("CheckOrigin with an allow-list")
	visit("  page on shop.example", listed, "https://shop.example")
	visit("  page on evil.example", listed, "https://evil.example")
}
