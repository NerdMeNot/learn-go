package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// Store is a concrete type, and NewStore returns it as one: callers get
// every method, and the nil check means what it says.
type Store struct{ items []string }

func NewStore() *Store { return &Store{} }

func (s *Store) Add(item string) { s.items = append(s.items, item) }
func (s *Store) Len() int        { return len(s.items) }

// Dump accepts the smallest interface it needs: any io.Writer.
func (s *Store) Dump(w io.Writer) {
	for _, it := range s.items {
		fmt.Fprintln(w, "-", it)
	}
}

func main() {
	s := NewStore()
	s.Add("apples")
	s.Add("pears")
	fmt.Println("len:", s.Len())

	s.Dump(os.Stdout) // to the terminal

	var b strings.Builder // or to a string
	s.Dump(&b)
	fmt.Printf("as a string: %q\n", b.String())
}
