// The same admin route, guarded two ways, and the same three requests sent to each.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func stats(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "revenue: 48,210")
}

func denied(w http.ResponseWriter) {
	http.Error(w, "not allowed", http.StatusUnauthorized)
}

// byPath looks at the URL to decide whether a request needs a token.
func byPath(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/admin") && r.Header.Get("Authorization") == "" {
			denied(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// always asks for a token. Which requests it sees is the router's decision.
func always(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			denied(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	checkThePath := chi.NewRouter()
	checkThePath.Use(middleware.CleanPath)
	checkThePath.Use(byPath)
	checkThePath.Get("/admin/stats", stats)

	guardTheGroup := chi.NewRouter()
	guardTheGroup.Use(middleware.CleanPath)
	guardTheGroup.Route("/admin", func(r chi.Router) {
		r.Use(always)
		r.Get("/stats", stats)
	})

	for _, app := range []struct {
		name    string
		handler http.Handler
	}{{"middleware checks r.URL.Path", checkThePath}, {"middleware is on the group", guardTheGroup}} {
		fmt.Println(app.name)
		for _, path := range []string{"/admin/stats", "//admin/stats", "/./admin/stats"} {
			rec := httptest.NewRecorder()
			app.handler.ServeHTTP(rec, httptest.NewRequest("GET", "http://example.com"+path, nil))
			fmt.Printf("  GET %-15s no token  ->  %d  %s\n", path, rec.Code, strings.TrimSpace(rec.Body.String()))
		}
	}
}
