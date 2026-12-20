package main

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"

	"github.com/maypok86/otter/v2"
)

// Version 8: otter in place of versions 3 to 7. Its Get coalesces loads, its
// refresh serves the old value while one reload runs, and the two calculators
// give each entry its own times: jittered refreshes, and a short life for
// "not found". The loader adds the one thing a cache cannot know, how many
// queries the database can take (at most maxQueries at once) and how long one
// of them may take before we stop believing in it.
var queryTimeout = 5 * time.Second

type Final struct {
	db       *DB
	instance int                         // which copy of the service this is (fleet.go runs ten)
	cache    *otter.Cache[int, *Product] // nil means "no such product"
	slots    chan struct{}
	loader   otter.Loader[int, *Product]
	tasks    sync.WaitGroup // otter's background work: refreshes, clean-up
}

func NewFinal(db *DB, maxQueries int) *Final {
	f := &Final{db: db, slots: make(chan struct{}, maxQueries)}
	f.cache = otter.Must(&otter.Options[int, *Product]{
		MaximumSize: 100_000,
		// Refresh in the background 50 to 60 minutes after each load.
		RefreshCalculator: otter.RefreshWritingFunc(func(e otter.Entry[int, *Product]) time.Duration {
			if e.Value == nil {
				return time.Hour // a missing product expires (below) long before this
			}
			return jittered(55*time.Minute, 5*time.Minute, e.Key, f.instance)
		}),
		// Never serve a product read more than two hours ago; ask again
		// about a missing one after a minute.
		ExpiryCalculator: otter.ExpiryWritingFunc(func(e otter.Entry[int, *Product]) time.Duration {
			if e.Value == nil {
				return time.Minute
			}
			return 2 * time.Hour
		}),
		Clock:    clock,
		Executor: func(fn func()) { f.tasks.Go(fn) },
	})
	f.loader = otter.LoaderFunc[int, *Product](f.load)
	return f
}

func (f *Final) load(ctx context.Context, id int) (*Product, error) {
	select {
	case f.slots <- struct{}{}: // wait for one of the maxQueries slots
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-f.slots }()

	// otter doesn't put a deadline on a load. Without this, one dead
	// connection keeps every visitor for this product waiting.
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	p, err := f.db.Product(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil // cache the absence
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (f *Final) Get(ctx context.Context, id int) (Product, error) {
	p, err := f.cache.Get(ctx, id, f.loader)
	if err != nil {
		return Product{}, err
	}
	if p == nil {
		return Product{}, sql.ErrNoRows
	}
	return *p, nil
}

// Wait waits for refreshes and other background work in flight.
func (f *Final) Wait() { f.tasks.Wait() }
