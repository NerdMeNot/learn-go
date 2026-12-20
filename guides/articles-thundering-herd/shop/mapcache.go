package main

import (
	"context"
	"sync"
	"time"
)

// Version 1: a map, a mutex and a time to live. Look in the map; on a miss,
// query the database and remember the answer for an hour.
type MapCache struct {
	db  *DB
	ttl time.Duration

	mu      sync.Mutex
	entries map[int]entry
}

type entry struct {
	p       Product
	expires time.Time
}

func NewMapCache(db *DB, ttl time.Duration) *MapCache {
	return &MapCache{db: db, ttl: ttl, entries: map[int]entry{}}
}

func (c *MapCache) Get(ctx context.Context, id int) (Product, error) {
	c.mu.Lock()
	e, ok := c.entries[id]
	c.mu.Unlock()
	if ok && clock.Now().Before(e.expires) {
		return e.p, nil
	}

	p, err := c.db.Product(ctx, id)
	if err != nil {
		return Product{}, err
	}
	c.mu.Lock()
	c.entries[id] = entry{p, clock.Now().Add(c.ttl)}
	c.mu.Unlock()
	return p, nil
}

func init() {
	scenarios["map"] = func() {
		db = NewDB(1000)
		c := NewMapCache(db, time.Hour)
		ctx := context.Background()

		clock.Set(9, 0)
		t := Steady(1000, 10, func(int) error { return page(ctx, c, 42) })
		say("1000 views of product 42, 10 at a time: %v", t)
		more(db.Stats())

		clock.Set(9, 59)
		t = Burst(1000, func(int) error { return page(ctx, c, 42) })
		say("1000 views at once: %v", t)
		more(db.Stats())

		clock.Set(10, 0)
		t = Burst(1000, func(int) error { return page(ctx, c, 42) })
		say("1000 views at once: %v", t)
		more(db.Stats())
	}
}
