package main

import (
	_ "embed"
	"log"
	"net/http"
)

//go:embed greeting.txt
var greeting string

func main() {
	log.SetFlags(0)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(greeting))
	})
	log.Println("listening on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
