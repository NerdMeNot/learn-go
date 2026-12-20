// A thousand requests, one after another, for a product that doesn't exist.
// The only difference between the two runs is what the loader returns when there's no row.
package main

import (
	"context"
	"fmt"

	"github.com/maypok86/otter/v2"
)

type Product struct {
	Name string
}

var queries int

// findProduct stands in for the database. It has one product, and counts how often it's asked.
func findProduct(id int) (p *Product, found bool) {
	queries++
	if id == 42 {
		return &Product{Name: "kettle"}, true
	}
	return nil, false
}

func run(name string, load otter.LoaderFunc[int, *Product]) {
	queries = 0
	cache := otter.Must(&otter.Options[int, *Product]{MaximumSize: 10_000})
	for range 1000 {
		cache.Get(context.Background(), 9999, load)
	}
	fmt.Printf("%-28s requests: 1000   database queries: %4d\n", name, queries)
}

func main() {
	run("loader returns ErrNotFound", func(ctx context.Context, id int) (*Product, error) {
		p, found := findProduct(id)
		if !found {
			return nil, otter.ErrNotFound
		}
		return p, nil
	})

	run("loader returns nil, nil", func(ctx context.Context, id int) (*Product, error) {
		p, _ := findProduct(id)
		return p, nil // a nil *Product means "we looked, and there isn't one"
	})
}
