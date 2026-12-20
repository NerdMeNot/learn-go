package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

func tasks(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Password") != "open sesame" {
		http.Error(w, "who are you?", http.StatusUnauthorized)
	}
	fmt.Fprintln(w, "buy Ana's surprise present")
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(tasks))
	defer srv.Close()

	resp, err := http.Get(srv.URL) // no password
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Println(resp.Status)
	fmt.Print(string(body))
}
