// The books API on Huma v2, which sits on top of the standard library's router.
package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"example.com/six/books"
	"example.com/six/mw"
)

type getInput struct {
	Title string `path:"title"`
}

type getOutput struct {
	Body books.Book
}

func getBook(ctx context.Context, in *getInput) (*getOutput, error) {
	b, ok := books.Find(in.Title)
	if !ok {
		return nil, huma.Error404NotFound("no book called '" + in.Title + "'")
	}
	return &getOutput{Body: books.Book{Title: b.Title, Author: b.Author}}, nil
}

type addInput struct {
	Body struct {
		Title string `json:"title"`
	}
}

type addOutput struct {
	Body struct {
		Saved string `json:"saved"`
	}
}

func addBook(ctx context.Context, in *addInput) (*addOutput, error) {
	out := &addOutput{}
	out.Body.Saved = in.Body.Title
	return out, nil
}

func main() {
	mux := http.NewServeMux()
	config := huma.DefaultConfig("Books", "1.0.0")
	config.CreateHooks = nil // leave the "$schema" links out of responses
	api := humago.New(mux, config)

	huma.Get(api, "/books/{title}", getBook)
	huma.Post(api, "/books", addBook, func(o *huma.Operation) { o.DefaultStatus = http.StatusCreated })

	var h http.Handler = mux
	if os.Getenv("RECOVER") != "" {
		h = mw.Recover(h) // same as net/http: it's a ServeMux underneath
	}
	if os.Getenv("LOG") != "" {
		h = mw.Log(h)
	}
	log.Fatal(http.ListenAndServe(":8006", h))
}
