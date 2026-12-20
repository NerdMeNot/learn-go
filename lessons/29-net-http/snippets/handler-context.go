package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

func main() {
	stopped := make(chan error, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(5 * time.Second): // a slow query
			fmt.Fprintln(w, "report ready")
		case <-r.Context().Done():
			stopped <- r.Context().Err()
		}
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL, nil)
	start := time.Now()
	_, err := http.DefaultClient.Do(req)
	fmt.Println("client:", err != nil, ctx.Err())
	fmt.Println("handler saw:", <-stopped)
	fmt.Println("well under 5s:", time.Since(start) < time.Second)
}
