package main

import "context"

// Version 0: no cache. Every page view is a query.
type NoCache struct{ db *DB }

func (s NoCache) Get(ctx context.Context, id int) (Product, error) {
	return s.db.Product(ctx, id)
}

func init() {
	scenarios["nocache"] = func() {
		db = NewDB(1000)
		clock.Set(9, 0)
		s := NoCache{db}
		ctx := context.Background()

		t := Steady(1000, 10, func(int) error { return page(ctx, s, 42) })
		say("1000 views of product 42, 10 at a time: %v", t)
		more(db.Stats())
	}
}
