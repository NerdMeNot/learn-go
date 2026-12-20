package main

import (
	"fmt"
	"net/http"
	"time"
)

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "hello")
	time.Sleep(5 * time.Second)
}

func main() {
	http.HandleFunc("/", hello)
	fmt.Println("listening on :8080")
	http.ListenAndServe(":8080", nil)
}
