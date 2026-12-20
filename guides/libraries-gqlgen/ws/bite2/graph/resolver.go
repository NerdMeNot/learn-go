package graph

import (
	"errors"

	"example.com/gqlapp/bite2/graph/model"
)

// Resolver is what gqlgen hands to every resolver. It is never regenerated.
type Resolver struct{}

var books = []*model.Book{
	{ID: "b1", Title: "A Wizard of Earthsea"},
	{ID: "b2", Title: "The Dispossessed"},
	{ID: "b3", Title: "Guards! Guards!"},
}

// lookup stands in for a database call. Book b2 is the unlucky one.
func lookup(bookID string) (*model.Author, error) {
	if bookID == "b2" {
		return nil, errors.New("dial tcp 10.0.0.7:5432: connection refused")
	}
	return &model.Author{ID: "a-" + bookID, Name: "Author of " + bookID}, nil
}
