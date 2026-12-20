package greet

import (
	"encoding/json"
	"net/http"
)

// NewMux returns a ServeMux with one route, GET /greet/{name}, which answers
// with the JSON {"greeting": "hello, <name>"} and the Content-Type
// application/json. Other methods get 405 and other paths 404 (the ServeMux
// does both for you).
func NewMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /greet/{name}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json") // before the first write
		json.NewEncoder(w).Encode(map[string]string{"greeting": "hello, " + r.PathValue("name")})
	})
	return mux
}
