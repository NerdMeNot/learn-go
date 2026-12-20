// The books API with chi: the handlers are plain net/http handlers, and chi adds
// the router, route groups and middleware.
package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func routes(s *store) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer) // a panic in a handler becomes a 500
	r.Route("/books", func(r chi.Router) {
		r.Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
			b, err := s.get(chi.URLParam(r, "id"))
			switch {
			case errors.Is(err, errNotFound):
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "no such book"})
			case err != nil:
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			default:
				writeJSON(w, http.StatusOK, b)
			}
		})
		r.Post("/", func(w http.ResponseWriter, r *http.Request) {
			var in struct{ Title string }
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			b, err := s.add(in.Title)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusCreated, b)
		})
	})
	return r
}

func main() {
	srv := httptest.NewServer(routes(newStore()))
	defer srv.Close()
	demo(srv.URL)
}
