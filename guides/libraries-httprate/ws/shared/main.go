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

func clientIP(r *http.Request) (string, error) {
	return httprate.CanonicalizeIP(middleware.GetClientIP(r.Context())), nil
}

func ok(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "ok") }

func send(h http.Handler, remote string) int {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = remote
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func run(name string, r *chi.Mux) {
	r.Get("/", ok)
	fmt.Println(name)
	fmt.Println("  Alice, 1st:", send(r, "192.0.2.1:1000"))
	fmt.Println("  Alice, 2nd:", send(r, "192.0.2.1:1000"))
	fmt.Println("  Bob,   1st:", send(r, "192.0.2.2:2000"))
}

func main() {
	// Two requests a minute per client.
	forgot := chi.NewRouter()
	forgot.Use(httprate.LimitBy(2, time.Minute, clientIP))
	run("no ClientIPFrom* middleware:", forgot)

	fixed := chi.NewRouter()
	fixed.Use(middleware.ClientIPFromRemoteAddr)
	fixed.Use(httprate.LimitBy(2, time.Minute, clientIP))
	run("with ClientIPFromRemoteAddr:", fixed)
}
