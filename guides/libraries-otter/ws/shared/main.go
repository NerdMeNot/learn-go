// Staff get half price. Two people buy the same kettle, one after the other.
package main

import (
	"context"
	"fmt"

	"github.com/maypok86/otter/v2"
)

type Product struct {
	Name    string
	Dollars int
}

var cache = otter.Must(&otter.Options[int, *Product]{MaximumSize: 10_000})

var load = otter.LoaderFunc[int, *Product](func(ctx context.Context, id int) (*Product, error) {
	fmt.Println("  (loading from the database, where the kettle costs $40)")
	return &Product{Name: "kettle", Dollars: 40}, nil
})

func checkout(who string, staff bool) {
	p, err := cache.Get(context.Background(), 42, load)
	if err != nil {
		panic(err)
	}
	if staff {
		p.Dollars /= 2
	}
	fmt.Printf("%-28s pays $%d\n", who, p.Dollars)
}

func main() {
	checkout("ada, a customer", false)
	checkout("grace, who works here", true)
	checkout("linus, a customer", false)
	checkout("barbara, a customer", false)
}
