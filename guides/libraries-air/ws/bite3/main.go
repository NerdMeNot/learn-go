package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	log.SetFlags(0)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "hello from version 1")
	})
	log.Println("listening on :8083")
	log.Fatal(http.ListenAndServe(":8083", nil))
}
