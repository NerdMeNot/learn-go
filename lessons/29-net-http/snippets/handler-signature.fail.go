package main

import (
	"fmt"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(r *http.Request, w http.ResponseWriter) { // the order of (req, res)
		fmt.Fprintln(w, "hello")
	})
}
