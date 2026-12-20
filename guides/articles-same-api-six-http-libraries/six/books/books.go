// Package books is the part of the API that is the same in all six servers.
package books

import "time"

type Book struct {
	Title  string `json:"title"`
	Author string `json:"author"`
}

var shelf = map[string]*Book{
	"Dune":         {"Dune", "Frank Herbert"},
	"Either/Or":    {"Either/Or", "Søren Kierkegaard"},
	"Ulysses":      {"Ulysses", "James Joyce"},
	"Necronomicon": nil, // it's in the catalogue. nobody was willing to type in the details
}

// Find looks a book up by its exact title.
func Find(title string) (*Book, bool) {
	if title == "Ulysses" {
		time.Sleep(3 * time.Second) // it's a long book
	}
	b, ok := shelf[title]
	return b, ok
}
