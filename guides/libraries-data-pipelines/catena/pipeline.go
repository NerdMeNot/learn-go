package main

import (
	"context"

	"github.com/NerdMeNot/catena"
	"github.com/NerdMeNot/catena/parallel"
)

func paid(o Order) bool { return o.Paid }

// revenue folds the paid orders into one total per country, then sorts the rows.
// FoldedBy and MapTo are generic methods (Go 1.27): each changes the element type
// in the middle of the chain.
func revenue(orders []Order) []countryTotal {
	return catena.FromSlice(orders).
		Filter(paid).
		FoldedBy(func(o Order) string { return o.Country },
			func(string) int { return 0 },
			func(sum int, o Order) int { return sum + o.Cents }).
		MapTo(func(c string, cents int) countryTotal { return countryTotal{c, cents} }).
		SortedByDesc(func(r countryTotal) int { return r.Cents }).
		Collect()
}

// largest keeps only n orders in memory while it reads the rest.
func largest(orders []Order, n int) []Order {
	return catena.FromSlice(orders).Filter(paid).TopNBy(n, func(o Order) int { return o.Cents })
}

// customers runs the lookups n at a time with parallel.Map; results come back in
// source order, and Collect stops at the first error.
func customers(ctx context.Context, s *service, orders []Order, n int) ([]Customer, error) {
	return catena.FromSlice(orders).
		Filter(paid).
		Map(func(o Order) int { return o.ID }).
		Then(parallel.Map(ctx, n, s.lookup)).
		Collect()
}
