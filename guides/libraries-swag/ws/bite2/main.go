// Three handlers with something wrong in their comments. Does swag notice?
package main

import (
	"encoding/json"
	"fmt"
	"sort"

	_ "example.com/notes/bite2/docs"
	"github.com/swaggo/swag"
)

// Note is one note.
type Note struct {
	Text string `json:"text"`
}

// main holds the general API info for swag.
//
//	@title		Typos API
//	@version	1.0
func main() {
	doc, err := swag.ReadDoc()
	if err != nil {
		panic(err)
	}
	var spec struct {
		Paths map[string]map[string]struct {
			Summary   string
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
			fmt.Printf("%-4s %-4s %-12q responses: %d\n", method, p, op.Summary, len(op.Responses))
		}
	}
	fmt.Println(len(paths), "paths documented, 3 handlers written")
}

// a has a typo in "Success".
//
//	@Summary	First
//	@Sucess		200	{object}	Note
//	@Router		/a [get]
func a() {}

// b has a blank line between its comment and its function.
//
//	@Summary	Second
//	@Success	200	{object}	Note
//	@Router		/b [get]

func b() {}

// c has no @Router line.
//
//	@Summary	Third
//	@Success	200	{object}	Note
func c() {}
