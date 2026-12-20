package main

import (
	"cmp"
	"context"
	"slices"

	"github.com/samber/lo"
	lop "github.com/samber/lo/parallel"
)

// revenue: keep the paid orders, group them by country, sum each group.
func revenue(orders []Order) []countryTotal {
	paid := lo.Filter(orders, func(o Order, _ int) bool { return o.Paid })
	groups := lo.GroupBy(paid, func(o Order) string { return o.Country })
	rows := lo.MapToSlice(groups, func(c string, os []Order) countryTotal {
		return countryTotal{c, lo.SumBy(os, func(o Order) int { return o.Cents })}
	})
	slices.SortFunc(rows, func(a, b countryTotal) int { return cmp.Compare(b.Cents, a.Cents) })
	return rows
}

// largest is the n paid orders with the largest totals.
func largest(orders []Order, n int) []Order {
	paid := lo.Filter(orders, func(o Order, _ int) bool { return o.Paid })
	slices.SortFunc(paid, func(a, b Order) int { return cmp.Compare(b.Cents, a.Cents) })
	return lo.Subset(paid, 0, uint(n))
}

// customers uses lo/parallel's Map. It takes no context, no limit and no error:
// n is ignored, and each result carries its own error.
func customers(ctx context.Context, s *service, orders []Order, n int) ([]Customer, error) {
	type result struct {
		c   Customer
		err error
	}
	paid := lo.Filter(orders, func(o Order, _ int) bool { return o.Paid })
	results := lop.Map(paid, func(o Order, _ int) result {
		c, err := s.lookup(ctx, o.ID)
		return result{c, err}
	})
	var out []Customer
	for _, r := range results {
		if r.err != nil {
			return nil, r.err
		}
		out = append(out, r.c)
	}
	return out, nil
}
