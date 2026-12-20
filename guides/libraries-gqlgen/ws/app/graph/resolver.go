package graph

import "example.com/gqlapp/app/graph/model"

// Resolver holds what the resolvers need. gqlgen never regenerates this file.
type Resolver struct {
	books []*model.Book
}

// NewResolver returns a resolver with three books in it.
func NewResolver() *Resolver {
	le := &model.Author{ID: "a1", Name: "Ursula K. Le Guin"}
	pr := &model.Author{ID: "a2", Name: "Terry Pratchett"}
	return &Resolver{books: []*model.Book{
		{ID: "b1", Title: "A Wizard of Earthsea", Author: le},
		{ID: "b2", Title: "The Dispossessed", Author: le},
		{ID: "b3", Title: "Guards! Guards!", Author: pr},
	}}
}
