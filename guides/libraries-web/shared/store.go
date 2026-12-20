package main

import (
	"errors"
	"strconv"
	"sync"
)

// Book is what the API stores and returns as JSON.
type Book struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

// store is the API's data: a map behind a mutex, the same in every version of the
// program, so the only difference between them is the routing and the handlers.
type store struct {
	mu    sync.Mutex
	books map[int]Book
	next  int
}

func newStore() *store {
	return &store{books: map[int]Book{1: {1, "The Go Programming Language"}}, next: 2}
}

var errNotFound = errors.New("not found")

// get looks a book up by the id as it arrived in the path.
func (s *store) get(id string) (Book, error) {
	n, err := strconv.Atoi(id)
	if err != nil {
		return Book{}, errors.New("bad id " + strconv.Quote(id))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.books[n]
	if !ok {
		return Book{}, errNotFound
	}
	return b, nil
}

func (s *store) add(title string) (Book, error) {
	if title == "" {
		return Book{}, errors.New("title is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b := Book{s.next, title}
	s.books[b.ID] = b
	s.next++
	return b, nil
}
