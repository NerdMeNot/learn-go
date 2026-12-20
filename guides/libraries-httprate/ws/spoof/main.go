package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
)

func ok(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "ok") }

// send makes one request from the given TCP address, with an optional
// X-Forwarded-For header, and returns the status code.
func send(h http.Handler, remote, xff string) int {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = remote
	if xff != "" {
		req.Header.Set("X-Forwarded-For", xff)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func clientIP(r *http.Request) (string, error) {
	return httprate.CanonicalizeIP(middleware.GetClientIP(r.Context())), nil
}

func main() {
	// Three requests a minute per client. The old helper trusts headers.
	old := httprate.LimitByRealIP(3, time.Minute)(http.HandlerFunc(ok))

	fmt.Println("LimitByRealIP, one attacker rotating X-Forwarded-For:")
	for i := 1; i <= 6; i++ {
		fmt.Printf("  request %d -> %d\n", i, send(old, "198.51.100.9:4000", fmt.Sprintf("10.0.0.%d", i)))
	}

	fmt.Println("LimitByRealIP, attacker uses up the victim's bucket:")
	for i := 1; i <= 3; i++ {
		send(old, "198.51.100.9:4000", "203.0.113.7")
	}
	fmt.Println("  the real 203.0.113.7 asks ->", send(old, "203.0.113.7:5000", ""))

	// The same two attacks against a limiter keyed on the TCP address.
	r := chi.NewRouter()
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(httprate.LimitBy(3, time.Minute, clientIP))
	r.Get("/", ok)

	fmt.Println("ClientIPFromRemoteAddr + LimitBy, same rotating attacker:")
	for i := 1; i <= 6; i++ {
		fmt.Printf("  request %d -> %d\n", i, send(r, "198.51.100.9:4000", fmt.Sprintf("10.0.0.%d", i)))
	}
	fmt.Println("  the real 203.0.113.7 asks ->", send(r, "203.0.113.7:5000", ""))
}
