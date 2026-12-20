package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "hello")
}

func main() {
	srv := httptest.NewServer(hello)
	defer srv.Close()
	fmt.Println(srv.URL)
}
