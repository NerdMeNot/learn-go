package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/brianvoe/gofakeit/v7"
)

// Customer is the shape of a row in the seed file. The fake tags say what
// kind of value each field should get.
type Customer struct {
	ID    int    `fake:"{number:1000,9999}"`
	Name  string `fake:"{name}"`
	City  string `fake:"{city}"`
	Plan  string `fake:"{randomstring:[free,pro,team]}"`
	Seats int    `fake:"{number:1,12}"`
}

// customers makes n fake customers. The same seed gives the same n.
func customers(seed uint64, n int) []Customer {
	faker := gofakeit.New(seed)
	out := make([]Customer, n)
	for i := range out {
		if err := faker.Struct(&out[i]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	return out
}

func main() {
	first := customers(42, 3)
	enc := json.NewEncoder(os.Stdout)
	for _, c := range first {
		enc.Encode(c)
	}

	again := customers(42, 3)
	other := customers(43, 3)
	fmt.Println("same seed, same rows:     ", slices.Equal(first, again))
	fmt.Println("different seed, same rows:", slices.Equal(first, other))
}
