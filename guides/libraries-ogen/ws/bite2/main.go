package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"

	"example.com/og/app/api"
)

// broken always fails the way a real database does: with details.
type broken struct{}

func (broken) ListNotes(ctx context.Context, p api.ListNotesParams) ([]api.Note, error) {
	return nil, errors.New("pq: password authentication failed for user \"notes_admin\" (host 10.0.0.5)")
}

func (broken) CreateNote(ctx context.Context, req *api.NewNote) (*api.Note, error) {
	return nil, errors.New("not used")
}

func (broken) GetNote(ctx context.Context, p api.GetNoteParams) (api.GetNoteRes, error) {
	return nil, errors.New("not used")
}

func get(h http.Handler) {
	ts := httptest.NewServer(h)
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/notes")
	if err != nil {
		panic(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Println(resp.StatusCode, string(body))
}

func main() {
	log.SetFlags(0)
	srv, err := api.NewServer(broken{})
	if err != nil {
		panic(err)
	}
	fmt.Println("-- default error handler")
	get(srv)

	// Same handler, but our own error handler decides what the caller sees.
	safe, err := api.NewServer(broken{}, api.WithErrorHandler(
		func(ctx context.Context, w http.ResponseWriter, r *http.Request, err error) {
			log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
			http.Error(w, "something went wrong", http.StatusInternalServerError)
		}))
	if err != nil {
		panic(err)
	}
	fmt.Println("-- with api.WithErrorHandler")
	get(safe)
}
