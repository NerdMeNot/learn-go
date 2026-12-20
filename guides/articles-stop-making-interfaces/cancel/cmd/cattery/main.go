package main

import (
	"fmt"
	"log"
	"net/http"
	"signup/handler"
	"signup/repository"
	"signup/service"
)

func main() {
	log.SetFlags(0)
	repo, err := repository.NewSQLite("app.db")
	if err != nil {
		log.Fatal(err)
	}
	svc := service.New(repo)
	fmt.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler.New(svc)))
}
