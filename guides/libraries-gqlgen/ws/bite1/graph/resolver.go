package graph

import (
	"sync/atomic"

	"example.com/gqlapp/bite1/graph/model"
)

// DB stands in for a database: maps in memory, and a counter of how many
// queries were "sent".
type DB struct {
	Queries atomic.Int64

	books    []*model.Book
	authorOf map[string]*model.Author
}

// NewDB returns six books by two authors.
func NewDB() *DB {
	le := &model.Author{ID: "a1", Name: "Ursula K. Le Guin"}
	pr := &model.Author{ID: "a2", Name: "Terry Pratchett"}
	return &DB{
		books: []*model.Book{
			{ID: "b1", Title: "A Wizard of Earthsea"},
			{ID: "b2", Title: "The Tombs of Atuan"},
			{ID: "b3", Title: "The Dispossessed"},
			{ID: "b4", Title: "Guards! Guards!"},
			{ID: "b5", Title: "Small Gods"},
			{ID: "b6", Title: "Night Watch"},
		},
		authorOf: map[string]*model.Author{
			"b1": le, "b2": le, "b3": le, "b4": pr, "b5": pr, "b6": pr,
		},
	}
}

// Books is one query: select * from books.
func (db *DB) Books() []*model.Book {
	db.Queries.Add(1)
	return db.books
}

// AuthorOf is one query: the author of one book.
func (db *DB) AuthorOf(bookID string) *model.Author {
	db.Queries.Add(1)
	return db.authorOf[bookID]
}

// AuthorsOf is one query for many books at once.
func (db *DB) AuthorsOf(bookIDs []string) ([]*model.Author, []error) {
	db.Queries.Add(1)
	authors := make([]*model.Author, len(bookIDs))
	for i, id := range bookIDs {
		authors[i] = db.authorOf[id]
	}
	return authors, nil
}

// Resolver is what gqlgen hands to every resolver. It is never regenerated.
type Resolver struct {
	DB *DB
}
