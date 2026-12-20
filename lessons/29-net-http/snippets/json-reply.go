package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

type Task struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func add(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json") // 1. headers
	w.WriteHeader(http.StatusCreated)                  // 2. status
	json.NewEncoder(w).Encode(Task{Title: "fix bike"}) // 3. body
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(add))
	defer srv.Close()

	resp, err := http.Post(srv.URL, "text/plain", nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Println(resp.Status)
	fmt.Println(resp.Header.Get("Content-Type"))
	fmt.Print(string(body))
}
