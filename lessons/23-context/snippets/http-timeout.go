package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

func main() {
	// A server that takes 300ms to answer, and stops early if the client goes away.
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(300 * time.Millisecond):
			fmt.Fprintln(w, "hello")
		case <-r.Context().Done(): // the client gave up
		}
	}))
	defer slow.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, slow.URL, nil)
	if err != nil {
		panic(err)
	}
	start := time.Now()
	_, err = http.DefaultClient.Do(req)
	fmt.Println("request failed:", err != nil)
	fmt.Println("because of the deadline:", errors.Is(err, context.DeadlineExceeded))
	fmt.Println("gave up well before 300ms:", time.Since(start) < 200*time.Millisecond)
}
