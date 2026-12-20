package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/getsentry/sentry-go"
	sentryhttp "github.com/getsentry/sentry-go/http"
)

func get(base, path string) {
	resp, err := http.Get(base + path)
	if err != nil {
		log.Fatal(err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
}

func main() {
	if err := sentry.Init(sentry.ClientOptions{Dsn: "http://key@localhost:9000/1"}); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	// Sets the user on this request's own hub.
	mux.HandleFunc("GET /hub/{user}", func(w http.ResponseWriter, r *http.Request) {
		sentry.GetHubFromContext(r.Context()).ConfigureScope(func(s *sentry.Scope) {
			s.SetUser(sentry.User{ID: r.PathValue("user")})
		})
	})
	// Sets the user with the package-level function, which means the global hub.
	mux.HandleFunc("GET /global/{user}", func(w http.ResponseWriter, r *http.Request) {
		sentry.ConfigureScope(func(s *sentry.Scope) {
			s.SetUser(sentry.User{ID: r.PathValue("user")})
		})
	})
	// A request from somebody we know nothing about, which fails.
	mux.HandleFunc("GET /fail", func(w http.ResponseWriter, r *http.Request) {
		sentry.GetHubFromContext(r.Context()).CaptureException(errors.New("lookup failed"))
	})

	srv := httptest.NewServer(sentryhttp.New(sentryhttp.Options{}).Handle(mux))
	defer srv.Close()

	get(srv.URL, "/hub/bob")
	get(srv.URL, "/fail")
	fmt.Println("after /hub/bob, then /fail:    flushed =", sentry.Flush(2*time.Second))

	get(srv.URL, "/global/alice")
	get(srv.URL, "/fail")
	fmt.Println("after /global/alice, then /fail: flushed =", sentry.Flush(2*time.Second))
}
