// Two patterns that match the same requests, with neither more specific: ServeMux
// refuses the second one when it is registered, not when a request arrives.
package main

import (
	"fmt"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /books/{id}", func(w http.ResponseWriter, r *http.Request) {})
	fmt.Println("registered GET /books/{id}")
	mux.HandleFunc("GET /books/{title}", func(w http.ResponseWriter, r *http.Request) {})
	fmt.Println("registered GET /books/{title}")
}
