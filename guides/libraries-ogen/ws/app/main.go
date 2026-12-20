package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"example.com/og/app/api"
)

// notes is our half of the deal: one method per operationId in openapi.yaml.
type notes struct {
	list []api.Note
}

func (n *notes) ListNotes(ctx context.Context, params api.ListNotesParams) ([]api.Note, error) {
	fmt.Println("  handler: limit is", params.Limit.Or(0))
	return n.list, nil
}

func (n *notes) CreateNote(ctx context.Context, req *api.NewNote) (*api.Note, error) {
	note := api.Note{ID: int64(len(n.list) + 1), Title: req.Title, Done: req.Done}
	n.list = append(n.list, note)
	return &note, nil
}

func (n *notes) GetNote(ctx context.Context, params api.GetNoteParams) (api.GetNoteRes, error) {
	for _, note := range n.list {
		if note.ID == params.ID {
			return &note, nil
		}
	}
	return &api.Problem{Message: fmt.Sprintf("no note %d", params.ID)}, nil
}

// raw sends a request without the generated client, the way any other program could.
func raw(method, url, body string) {
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		panic(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	fmt.Println(method, resp.Request.URL.RequestURI(), "->", resp.StatusCode, strings.TrimSpace(string(out)))
}

func main() {
	srv, err := api.NewServer(&notes{})
	if err != nil {
		panic(err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()

	// The generated client talks to the generated server.
	client, err := api.NewClient(ts.URL)
	if err != nil {
		panic(err)
	}
	ctx := context.Background()

	created, err := client.CreateNote(ctx, &api.NewNote{Title: "buy milk"})
	fmt.Println("created:", created.ID, created.Title, err)

	res, err := client.GetNote(ctx, api.GetNoteParams{ID: 1})
	if note, ok := res.(*api.Note); ok {
		fmt.Println("got:", note.Title, "done is set:", note.Done.IsSet(), err)
	}
	res, err = client.GetNote(ctx, api.GetNoteParams{ID: 7})
	if problem, ok := res.(*api.Problem); ok {
		fmt.Println("not found:", problem.Message, err)
	}

	all, err := client.ListNotes(ctx, api.ListNotesParams{})
	fmt.Println("listed:", len(all), err)

	// Requests that break the spec never reach our handlers.
	raw("POST", ts.URL+"/notes", `{"title": ""}`)
	raw("GET", ts.URL+"/notes?limit=0", "")
}
