// A tiny notes API, documented with swag comments. Run `go tool swag init`
// in this folder first: it writes the docs package imported below.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"

	_ "example.com/notes/app/docs"
	"github.com/swaggo/swag"
)

// Note is one note.
type Note struct {
	ID   int    `json:"id" example:"1"`
	Text string `json:"text" example:"buy milk"`
}

// NewNote is what you send to create a note.
type NewNote struct {
	Text string `json:"text" binding:"required" example:"buy milk"`
}

// ErrorBody is what every failure sends back.
type ErrorBody struct {
	Error string `json:"error" example:"note not found"`
}

var notes = map[string]Note{"1": {ID: 1, Text: "buy milk"}}

// main holds the general API info for swag.
//
//	@title			Notes API
//	@version		1.0
//	@description	A tiny notes API.
//	@BasePath		/
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes/{id}", getNote)
	mux.HandleFunc("POST /notes", createNote)
	mux.HandleFunc("GET /doc.json", func(w http.ResponseWriter, r *http.Request) {
		doc, err := swag.ReadDoc()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		io.WriteString(w, doc)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	// What the server says about itself at /doc.json.
	var spec struct {
		Info  struct{ Title, Version string }
		Paths map[string]map[string]struct {
			Summary   string
			Responses map[string]struct{ Description string }
		}
	}
	get(srv.URL+"/doc.json", &spec)
	fmt.Printf("%s %s\n", spec.Info.Title, spec.Info.Version)
	var paths []string
	for p := range spec.Paths {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		for method, op := range spec.Paths[p] {
			var codes []string
			for code := range op.Responses {
				codes = append(codes, code)
			}
			sort.Strings(codes)
			fmt.Printf("  %-5s %-12s %-16q responses %v\n", method, p, op.Summary, codes)
		}
	}

	// And the API itself.
	fmt.Println()
	for _, id := range []string{"1", "9"} {
		resp, err := http.Get(srv.URL + "/notes/" + id)
		if err != nil {
			panic(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Printf("GET /notes/%s -> %d %s", id, resp.StatusCode, body)
	}
}

func get(url string, v any) {
	resp, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		panic(err)
	}
}

// getNote returns one note.
//
//	@Summary	Get a note
//	@Param		id	path		int	true	"Note ID"
//	@Success	200	{object}	Note
//	@Failure	404	{object}	ErrorBody
//	@Router		/notes/{id} [get]
func getNote(w http.ResponseWriter, r *http.Request) {
	n, ok := notes[r.PathValue("id")]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(ErrorBody{Error: "note not found"})
		return
	}
	json.NewEncoder(w).Encode(n)
}

// createNote adds a note.
//
//	@Summary	Create a note
//	@Param		note	body		NewNote	true	"The note"
//	@Success	201		{object}	Note
//	@Failure	400		{object}	ErrorBody
//	@Router		/notes [post]
func createNote(w http.ResponseWriter, r *http.Request) {
	var in NewNote
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Text == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorBody{Error: "text is required"})
		return
	}
	n := Note{ID: len(notes) + 1, Text: in.Text}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(n)
}
