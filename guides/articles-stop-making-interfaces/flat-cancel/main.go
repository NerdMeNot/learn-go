package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	log.SetFlags(0)
	users, err := Open("app.db")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", routes(users)))
}
