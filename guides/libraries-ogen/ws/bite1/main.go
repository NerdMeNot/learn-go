package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"example.com/og/app/api"
)

// sloppy builds a note whose title is longer than the spec allows (maxLength: 20).
type sloppy struct{ check bool }

func (s sloppy) CreateNote(ctx context.Context, req *api.NewNote) (*api.Note, error) {
	note := &api.Note{ID: 1, Title: req.Title + ", and then a very long afterthought"}
	if s.check {
		if err := note.Validate(); err != nil {
			return nil, err
		}
	}
	return note, nil
}

func (sloppy) ListNotes(ctx context.Context, p api.ListNotesParams) ([]api.Note, error) {
	return nil, errors.New("not used")
}

func (sloppy) GetNote(ctx context.Context, p api.GetNoteParams) (api.GetNoteRes, error) {
	return nil, errors.New("not used")
}

func try(h api.Handler) {
	srv, err := api.NewServer(h)
	if err != nil {
		panic(err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()

	// A plain HTTP client sees whatever the server sends.
	resp, err := http.Post(ts.URL+"/notes", "application/json", strings.NewReader(`{"title":"milk"}`))
	if err != nil {
		panic(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Println("plain client:", resp.StatusCode, strings.TrimSpace(string(body)))

	// The generated client checks the response against the spec.
	client, err := api.NewClient(ts.URL)
	if err != nil {
		panic(err)
	}
	note, err := client.CreateNote(context.Background(), &api.NewNote{Title: "milk"})
	fmt.Println("generated client:", note, err)
}

func main() {
	fmt.Println("-- as written")
	try(sloppy{})
	fmt.Println("-- with Validate() before returning")
	try(sloppy{check: true})
}
