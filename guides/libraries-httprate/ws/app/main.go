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

// clientIP reads the address that chi's ClientIPFrom* middleware worked out.
func clientIP(r *http.Request) (string, error) {
	return httprate.CanonicalizeIP(middleware.GetClientIP(r.Context())), nil
}

func main() {
	r := chi.NewRouter()
	r.Use(middleware.ClientIPFromRemoteAddr)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "home: no limit")
	})
	r.Group(func(r chi.Router) {
		// Three searches a minute per client address.
		r.Use(httprate.LimitBy(3, time.Minute, clientIP))
		r.Get("/search", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintln(w, "results")
		})
	})

	srv := httptest.NewServer(r)
	defer srv.Close()

	for i := 1; i <= 5; i++ {
		resp, err := http.Get(srv.URL + "/search")
		if err != nil {
			panic(err)
		}
		resp.Body.Close()
		fmt.Printf("search %d: %d  limit=%q remaining=%q retry-after=%q\n", i, resp.StatusCode,
			resp.Header.Get("X-RateLimit-Limit"),
			resp.Header.Get("X-RateLimit-Remaining"),
			resp.Header.Get("Retry-After"))
	}
	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		panic(err)
	}
	resp.Body.Close()
	fmt.Println("home:", resp.StatusCode)
}
