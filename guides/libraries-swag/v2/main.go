// The same notes comments, run through the v2 release candidate with --v3.1.
package main

import (
	"encoding/json"
	"fmt"

	_ "example.com/notesv2/docs"
	"github.com/swaggo/swag/v2"
)

// Note is one note.
type Note struct {
	ID   int    `json:"id" example:"1"`
	Text string `json:"text" example:"buy milk"`
}

// ErrorBody is what every failure sends back.
type ErrorBody struct {
	Error string `json:"error" example:"note not found"`
}

// main holds the general API info for swag.
//
//	@title		Notes API
//	@version	1.0
func main() {
	doc, err := swag.ReadDoc()
	if err != nil {
		panic(err)
	}
	var spec struct {
		Openapi    string
		Swagger    string
		Components struct {
			Schemas map[string]json.RawMessage
		}
	}
	if err := json.Unmarshal([]byte(doc), &spec); err != nil {
		panic(err)
	}
	fmt.Printf("openapi %q, swagger %q\n", spec.Openapi, spec.Swagger)
	for name := range spec.Components.Schemas {
		fmt.Println("component schema:", name)
	}
}

// getNote returns one note.
//
//	@Summary	Get a note
//	@Success	200	{object}	Note
//	@Failure	404	{object}	ErrorBody
//	@Router		/notes/{id} [get]
func getNote() {}
