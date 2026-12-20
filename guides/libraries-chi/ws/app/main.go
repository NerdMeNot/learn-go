// A small API with chi: one open route with a URL parameter, and an /admin group
// that needs a token. Everything here is a plain net/http handler.
package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

var notes = map[string]string{"1": "buy milk", "2": "call the bank"}

func getNote(w http.ResponseWriter, r *http.Request) {
	text, ok := notes[chi.URLParam(r, "id")]
	if !ok {
		http.Error(w, "no such note", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"text": text})
}

func stats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]int{"notes": len(notes)})
}

func requireToken(token string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+token {
				http.Error(w, "not allowed", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)

	r.Get("/notes/{id}", getNote)

	r.Route("/admin", func(r chi.Router) {
		r.Use(requireToken("letmein")) // applies to this group and nothing else
		r.Get("/stats", stats)
	})

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
