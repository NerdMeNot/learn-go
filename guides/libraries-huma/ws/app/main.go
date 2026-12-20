// A small bookshelf API with Huma. The handlers are plain functions of typed
// input and output; the validation and the OpenAPI document come from the types.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"example.com/shelf/probe"
)

type Book struct {
	Title  string `json:"title" minLength:"1" maxLength:"60" example:"Dune" doc:"What's on the cover"`
	Rating int    `json:"rating" minimum:"1" maximum:"5" doc:"Stars, 1 to 5"`
}

type GetBookInput struct {
	ID int `path:"id" minimum:"1" doc:"Book number"`
}

type BookOutput struct {
	Body Book
}

type AddBookInput struct {
	Body Book
}

var shelf = map[int]Book{1: {Title: "Dune", Rating: 5}}

func main() {
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("Bookshelf", "1.0.0"))

	huma.Get(api, "/books/{id}", func(ctx context.Context, in *GetBookInput) (*BookOutput, error) {
		b, ok := shelf[in.ID]
		if !ok {
			return nil, huma.Error404NotFound("no such book")
		}
		return &BookOutput{Body: b}, nil
	})

	huma.Post(api, "/books", func(ctx context.Context, in *AddBookInput) (*BookOutput, error) {
		shelf[len(shelf)+1] = in.Body
		return &BookOutput{Body: in.Body}, nil
	})

	probe.Do(mux, "GET", "/books/1", "")
	probe.Do(mux, "GET", "/books/2", "")
	probe.Do(mux, "POST", "/books", `{"title":"Emma","rating":4}`)
	probe.Do(mux, "POST", "/books", `{"title":"","rating":9}`)

	// The document Huma built from the types above, as a client would fetch it.
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/openapi.json", nil))
	var spec map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
		panic(err)
	}
	schema := spec["components"].(map[string]any)["schemas"].(map[string]any)["Book"]
	out, _ := json.MarshalIndent(schema, "", "  ")
	fmt.Println("components.schemas.Book in /openapi.json:")
	fmt.Println(string(out))
}
