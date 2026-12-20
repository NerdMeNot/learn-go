// A logging middleware that wants the route pattern, asking before and after the handler runs.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/go-chi/chi/v5"
)

func logRoute(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		before := chi.RouteContext(r.Context()).RoutePattern()
		next.ServeHTTP(w, r)
		after := chi.RouteContext(r.Context()).RoutePattern()
		fmt.Printf("%-12s before: %-14q after: %q\n", r.URL.Path, before, after)
	})
}

func main() {
	r := chi.NewRouter()
	r.Use(logRoute)
	r.Get("/notes/{id}", func(w http.ResponseWriter, r *http.Request) {})

	for _, path := range []string{"/notes/1", "/notes/2", "/notes/8931"} {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", path, nil))
	}
}
