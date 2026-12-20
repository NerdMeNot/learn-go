// A documented API whose routes changed after the comments were written.
// The program reads the spec swag generated and calls every documented route.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"

	_ "example.com/notes/bite3/docs"
	"github.com/swaggo/swag"
)

// main holds the general API info for swag.
//
//	@title		Drift API
//	@version	1.0
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v2/notes/{id}", getNote)
	mux.HandleFunc("POST /v2/notes", createNote)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	doc, err := swag.ReadDoc()
	if err != nil {
		panic(err)
	}
	var spec struct {
		Paths map[string]map[string]struct {
			Responses map[string]json.RawMessage
		}
	}
	if err := json.Unmarshal([]byte(doc), &spec); err != nil {
		panic(err)
	}
	var paths []string
	for p := range spec.Paths {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		for method, op := range spec.Paths[p] {
			var documented []string
			for code := range op.Responses {
				documented = append(documented, code)
			}
			sort.Strings(documented)
			url := srv.URL + strings.ReplaceAll(p, "{id}", "1")
			req, _ := http.NewRequest(strings.ToUpper(method), url, strings.NewReader(`{"text":"hi"}`))
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				panic(err)
			}
			resp.Body.Close()
			fmt.Printf("%-4s %-14s documented %v, got %d\n", strings.ToUpper(method), p, documented, resp.StatusCode)
		}
	}
}

// getNote returns one note.
//
//	@Summary	Get a note
//	@Param		id	path		int	true	"Note ID"
//	@Success	200	{string}	string
//	@Router		/notes/{id} [get]
func getNote(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "buy milk")
}

// createNote adds a note.
//
//	@Summary	Create a note
//	@Success	200	{string}	string
//	@Router		/v2/notes [post]
func createNote(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, "ok")
}
