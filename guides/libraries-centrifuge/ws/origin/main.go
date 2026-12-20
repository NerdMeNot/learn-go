package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/centrifugal/centrifuge"
)

// upgrade sends the request a browser sends to open a WebSocket, with the
// Origin header a page at that address would add, and returns the status.
func upgrade(serverURL, origin string) string {
	req, err := http.NewRequest(http.MethodGet, serverURL+"/ws", nil)
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Sec-WebSocket-Version", "13")
	req.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	return resp.Status
}

func serve(cfg centrifuge.WebsocketConfig) *httptest.Server {
	node, err := centrifuge.New(centrifuge.Config{})
	if err != nil {
		log.Fatal(err)
	}
	node.OnConnecting(func(ctx context.Context, e centrifuge.ConnectEvent) (centrifuge.ConnectReply, error) {
		return centrifuge.ConnectReply{Credentials: &centrifuge.Credentials{UserID: "anyone"}}, nil
	})
	if err := node.Run(); err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/ws", centrifuge.NewWebsocketHandler(node, cfg))
	return httptest.NewServer(mux)
}

func main() {
	srv := serve(centrifuge.WebsocketConfig{})
	defer srv.Close()
	fmt.Println("default settings:")
	fmt.Println("  page on the same host:        ", upgrade(srv.URL, srv.URL))
	fmt.Println("  page on localhost:3000:       ", upgrade(srv.URL, "http://localhost:3000"))
	fmt.Println("  no Origin header (not a page):", upgrade(srv.URL, ""))

	trusted := serve(centrifuge.WebsocketConfig{
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			return origin == "" || origin == "http://localhost:3000"
		},
	})
	defer trusted.Close()
	fmt.Println("with CheckOrigin set to allow localhost:3000:")
	fmt.Println("  page on localhost:3000:       ", upgrade(trusted.URL, "http://localhost:3000"))
	fmt.Println("  page on evil.example:         ", upgrade(trusted.URL, "https://evil.example"))
	_ = strings.TrimSpace
}
