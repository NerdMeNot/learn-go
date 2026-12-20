package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

func balance(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer secret-token" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	fmt.Fprintln(w, "balance: 1024.50")
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(balance))
	defer srv.Close()

	resp, err := http.Get(srv.URL) // no Authorization header
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("status: %d\nbody: %q\n", resp.StatusCode, body)
}
