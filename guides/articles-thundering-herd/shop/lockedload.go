package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// Version 2: hold the lock while loading, so a second request for an expired
// product waits for the first one's query instead of sending its own.
type LockedCache struct {
	db  *DB
	ttl time.Duration

	mu      sync.Mutex
	entries map[int]entry
}

func NewLockedCache(db *DB, ttl time.Duration) *LockedCache {
	return &LockedCache{db: db, ttl: ttl, entries: map[int]entry{}}
}

func (c *LockedCache) Get(ctx context.Context, id int) (Product, error) {
	c.mu.Lock()
	defer c.mu.Unlock() // held until the query is done
	if e, ok := c.entries[id]; ok && clock.Now().Before(e.expires) {
		return e.p, nil
	}
	p, err := c.db.Product(ctx, id)
	if err != nil {
		return Product{}, err
	}
	c.entries[id] = entry{p, clock.Now().Add(c.ttl)}
	return p, nil
}

func init() {
	scenarios["locked"] = func() {
		db = NewDB(1000)
		c := NewLockedCache(db, time.Hour)
		ctx := context.Background()

		clock.Set(9, 0)
		page(ctx, c, 7)
		clock.Set(9, 30)
		page(ctx, c, 42)
		db.Stats()

		clock.Set(10, 30)
		t := Burst(1000, func(int) error { return page(ctx, c, 42) })
		say("1000 views of product 42 at once: %v", t)
		more(db.Stats())

		// Product 7 was cached at 9:00, so it has expired; 42 is fresh until 11:30.
		clock.Set(10, 31)
		say("product 7 expired, and its query is slow; 1000 views of product 42 (cached)")
		more(fmt.Sprintf("views of 42 served while 7's query was still running: %d of 1000",
			servedDuringSlowQuery(c, 7, 42, 1000)))
		more(db.Stats())

		clock.Set(12, 0)
		t = Burst(100, func(i int) error { return page(ctx, c, 100+i) })
		say("100 views of 100 different products, none cached: %v", t)
		more(db.Stats())
	}
}

// servedDuringSlowQuery makes the query for product slow take two seconds and
// starts a page for it. While that query runs, n views of product id arrive at
// once. It returns how many of them were served before the slow query ended.
func servedDuringSlowQuery(s Store, slow, id, n int) int {
	db.SlowFor(slow, 2*time.Second)
	defer db.SlowFor(slow, 0)
	done := make(chan error)
	go func() { done <- page(context.Background(), s, slow) }()
	for !db.Running(slow) {
		time.Sleep(time.Millisecond)
	}
	var served atomic.Int64
	Burst(n, func(int) error {
		err := page(context.Background(), s, id)
		if err == nil && db.Running(slow) {
			served.Add(1)
		}
		return err
	})
	<-done
	return int(served.Load())
}
