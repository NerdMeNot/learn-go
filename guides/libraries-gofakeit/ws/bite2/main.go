package main

import (
	"fmt"

	"github.com/brianvoe/gofakeit/v7"
)

func main() {
	faker := gofakeit.New(1)
	for _, n := range []int{1_000, 10_000, 100_000} {
		emails := map[string]bool{}
		names := map[string]bool{}
		for range n {
			emails[faker.Email()] = true
			names[faker.Name()] = true
		}
		fmt.Printf("%7d made: %7d distinct emails, %7d distinct names\n", n, len(emails), len(names))
	}
}
