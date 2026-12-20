package main

import (
	"fmt"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {})
	fmt.Println("first pattern registered")
	mux.HandleFunc("GET /users/{name}", func(w http.ResponseWriter, r *http.Request) {})
	fmt.Println("never printed")
}
