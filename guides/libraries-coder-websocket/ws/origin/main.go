package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/coder/websocket"
)

func main() {
	hello := func(opts *websocket.AcceptOptions) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			c, err := websocket.Accept(w, r, opts)
			if err != nil {
				return
			}
			c.Close(websocket.StatusNormalClosure, "hi")
		}
	}
	mux := http.NewServeMux()
	mux.Handle("/default", hello(nil))
	mux.Handle("/allowed", hello(&websocket.AcceptOptions{OriginPatterns: []string{"localhost:5173"}}))
	srv := httptest.NewServer(mux)
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	try := func(path, origin string) {
		header := http.Header{}
		if origin != "" {
			header.Set("Origin", origin)
		}
		_, resp, err := websocket.Dial(ctx, srv.URL+path, &websocket.DialOptions{HTTPHeader: header})
		if err != nil {
			fmt.Printf("%-9s origin %-24q refused: %d\n", path, origin, resp.StatusCode)
			return
		}
		fmt.Printf("%-9s origin %-24q connected: %d\n", path, origin, resp.StatusCode)
	}

	try("/default", "")
	try("/default", "http://localhost:5173")
	try("/allowed", "http://localhost:5173")
	try("/allowed", "https://evil.example")
}
