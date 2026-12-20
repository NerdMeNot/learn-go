package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/go-chi/httprate"
)

func main() {
	// Two requests per three seconds, one shared bucket.
	h := httprate.LimitBy(2, 3*time.Second, httprate.Key("*"))(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	start := time.Now()

	ask := func() *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
		return rec
	}

	for i := 1; i <= 3; i++ {
		rec := ask()
		fmt.Printf("request %d -> %d  Retry-After=%q\n", i, rec.Code, rec.Header().Get("Retry-After"))
	}

	time.Sleep(3 * time.Second)
	fmt.Println("after waiting the 3 seconds we were told ->", ask().Code)

	for ask().Code != http.StatusOK {
		time.Sleep(50 * time.Millisecond)
	}
	fmt.Printf("first request let through, %.1f seconds after the start\n", time.Since(start).Seconds())
}
