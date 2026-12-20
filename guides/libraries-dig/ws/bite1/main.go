package main

import (
	"fmt"

	"go.uber.org/dig"
)

type Users interface {
	Name(id int) string
}

type Store struct{}

func NewStore() *Store { return &Store{} }

func (*Store) Name(id int) string { return "Ada" }

func main() {
	c := dig.New()
	// dig.As says "provide this as a Users". It does not also keep it as a *Store.
	if err := c.Provide(NewStore, dig.As(new(Users))); err != nil {
		fmt.Println("provide:", err)
		return
	}

	err := c.Invoke(func(u Users) { fmt.Println("asked for Users: got", u.Name(1)) })
	fmt.Println("Users error:", err)

	err = c.Invoke(func(s *Store) { fmt.Println("asked for *Store: got", s.Name(1)) })
	fmt.Println("*Store error:", err)
}
