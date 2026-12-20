package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// Greet answers GET /greet?name=Ada with {"greeting":"hello, Ada"}.
func Greet(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"greeting": "hello, " + name})
}

func main() {
	http.HandleFunc("GET /greet", Greet)
	log.Fatal(http.ListenAndServe("localhost:8080", nil))
}
