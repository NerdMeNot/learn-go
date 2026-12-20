// The same Book type is used to read requests and to write responses.
// Requests are checked against it. What about responses?
package main

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"example.com/shelf/probe"
)

type Book struct {
	Title  string `json:"title"`
	Rating int    `json:"rating" minimum:"1" maximum:"5"`
}

type BookOutput struct {
	Body Book
}

func main() {
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("Bookshelf", "1.0.0"))

	huma.Post(api, "/books", func(ctx context.Context, in *struct{ Body Book }) (*BookOutput, error) {
		return &BookOutput{Body: in.Body}, nil
	})
	huma.Get(api, "/books/latest", func(ctx context.Context, _ *struct{}) (*BookOutput, error) {
		// Imagine a row somebody edited by hand in the database.
		return &BookOutput{Body: Book{Title: "Dune", Rating: 99}}, nil
	})

	probe.Do(mux, "POST", "/books", `{"title":"Dune","rating":99}`)
	probe.Do(mux, "GET", "/books/latest", "")
}
