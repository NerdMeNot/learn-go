package main

import (
	"fmt"
	"slices"

	"github.com/samber/lo"
)

func main() {
	big := lo.Filter(orders, func(o Order, _ int) bool { return o.Cents > 20_000 })
	fmt.Println("lo.Filter:      len", len(big), "cap", cap(big))

	big = slices.Collect(func(yield func(Order) bool) {
		for _, o := range orders {
			if o.Cents > 20_000 && !yield(o) {
				return
			}
		}
	})
	fmt.Println("slices.Collect: len", len(big), "cap", cap(big))
}
