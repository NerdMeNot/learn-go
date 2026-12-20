package main

import (
	"cmp"
	"context"
	"iter"
	"slices"
	"sync"
)

// revenue sums the paid orders per country: a map, then its keys sorted by total.
func revenue(orders []Order) []countryTotal {
	sum := map[string]int{}
	for _, o := range orders {
		if o.Paid {
			sum[o.Country] += o.Cents
		}
	}
	rows := make([]countryTotal, 0, len(sum))
	for c, cents := range sum {
		rows = append(rows, countryTotal{c, cents})
	}
	slices.SortFunc(rows, func(a, b countryTotal) int { return cmp.Compare(b.Cents, a.Cents) })
	return rows
}

// filter is the adapter the iter package does not have: it yields the values of
// seq that keep returns true for. Nothing runs until something ranges over it.
func filter[T any](seq iter.Seq[T], keep func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

// largest is the n paid orders with the largest totals.
func largest(orders []Order, n int) []Order {
	paid := filter(slices.Values(orders), func(o Order) bool { return o.Paid })
	byTotal := slices.SortedFunc(paid, func(a, b Order) int { return cmp.Compare(b.Cents, a.Cents) })
	return byTotal[:min(n, len(byTotal))]
}

// customers looks up the customer of every paid order, at most n at a time, and
// returns them in order. The first error cancels the lookups still running.
func customers(ctx context.Context, s *service, orders []Order, n int) ([]Customer, error) {
	ids := slices.Collect(filter(slices.Values(orders), func(o Order) bool { return o.Paid }))
	return mapBounded(ctx, n, ids, func(ctx context.Context, o Order) (Customer, error) {
		return s.lookup(ctx, o.ID)
	})
}

// mapBounded is the worker pool written by hand: a channel of n tokens bounds the
// goroutines, each result goes to its own index, and the first error cancels the rest.
func mapBounded[T, U any](ctx context.Context, n int, in []T, f func(context.Context, T) (U, error)) ([]U, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	out := make([]U, len(in))
	tokens := make(chan struct{}, n)
	var wg sync.WaitGroup
	var once sync.Once
	var first error
	for i, v := range in {
		select {
		case tokens <- struct{}{}:
		case <-ctx.Done():
		}
		if ctx.Err() != nil {
			break
		}
		wg.Go(func() {
			defer func() { <-tokens }()
			u, err := f(ctx, v)
			if err != nil {
				once.Do(func() { first = err; cancel() })
				return
			}
			out[i] = u
		})
	}
	wg.Wait()
	if first != nil {
		return nil, first
	}
	return out, ctx.Err()
}
