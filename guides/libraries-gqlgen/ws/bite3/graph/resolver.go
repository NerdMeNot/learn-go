package graph

import (
	"fmt"

	"example.com/gqlapp/bite3/graph/model"
)

// Resolver is what gqlgen hands to every resolver. It is never regenerated.
type Resolver struct {
	books []*model.Book
}

// NewResolver returns two authors with three books each. Every book points
// at its author, and every author at their books.
func NewResolver() *Resolver {
	r := &Resolver{}
	for _, name := range []string{"Ursula K. Le Guin", "Terry Pratchett"} {
		a := &model.Author{ID: fmt.Sprint("a", len(r.books)), Name: name}
		for i := 1; i <= 3; i++ {
			b := &model.Book{ID: fmt.Sprint("b", len(r.books)+1), Title: fmt.Sprint(name, " #", i), Author: a}
			a.Books = append(a.Books, b)
			r.books = append(r.books, b)
		}
	}
	return r
}
