package greet

import "net/http"

// NewMux returns a ServeMux with one route, GET /greet/{name}, which answers
// with the JSON {"greeting": "hello, <name>"} and the Content-Type
// application/json. Other methods get 405 and other paths 404 (the ServeMux
// does both for you).
func NewMux() *http.ServeMux {
	panic(`TODO: mux.HandleFunc("GET /greet/{name}", ...), r.PathValue("name"), w.Header().Set before json.NewEncoder(w).Encode`)
}
