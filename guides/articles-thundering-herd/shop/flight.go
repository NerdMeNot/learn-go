package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

// Version 3: the map from version 1, with its lock held only to read and write
// it, and a singleflight.Group so that one query runs per product at a time.
type FlightCache struct {
	db  *DB
	ttl time.Duration

	mu      sync.Mutex
	entries map[int]entry
	loads   singleflight.Group
}

func NewFlightCache(db *DB, ttl time.Duration) *FlightCache {
	return &FlightCache{db: db, ttl: ttl, entries: map[int]entry{}}
}

func (c *FlightCache) lookup(id int) (Product, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[id]
	return e.p, ok && clock.Now().Before(e.expires)
}

func (c *FlightCache) Get(ctx context.Context, id int) (Product, error) {
	if p, ok := c.lookup(id); ok {
		return p, nil
	}
	v, err, _ := c.loads.Do(strconv.Itoa(id), func() (any, error) {
		return c.load(ctx, id)
	})
	return v.(Product), err
}

// load runs once per product at a time, for every caller waiting on it.
func (c *FlightCache) load(ctx context.Context, id int) (Product, error) {
	if p, ok := c.lookup(id); ok { // filled just before this flight started
		return p, nil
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
	scenarios["flight"] = func() {
		db = NewDB(1000)
		c := NewFlightCache(db, time.Hour)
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

	scenarios["flight-error"] = func() {
		db = NewDB(1000)
		c := NewFlightCache(db, time.Hour)
		ctx := context.Background()

		clock.Set(10, 0)
		db.FailNext(42, errors.New("connection reset by peer"))
		t := Burst(1000, func(int) error { return page(ctx, c, 42) })
		say("one query fails; 1000 views of product 42 at once: %v", t)
		more(db.Stats())

		clock.Add(time.Second)
		t = Burst(1000, func(int) error { return page(ctx, c, 42) })
		say("one second later, 1000 more: %v", t)
		more(db.Stats())
	}

	scenarios["flight-cancel"] = func() {
		db = NewDB(1000)
		c := NewFlightCache(db, time.Hour)
		cancelOneThenBurst(c)
	}
}

// cancelOneThenBurst has one visitor start loading product 42 (a slow query
// today), 999 more arrive while it runs, and then the first one closes the tab.
func cancelOneThenBurst(s Store) {
	clock.Set(10, 0)
	db.SlowFor(42, 300*time.Millisecond)

	first, closeTab := context.WithCancel(context.Background())
	firstErr := make(chan error)
	go func() { firstErr <- page(first, s, 42) }()
	for !db.Running(42) {
		time.Sleep(time.Millisecond)
	}
	go func() {
		time.Sleep(100 * time.Millisecond)
		closeTab()
	}()
	t := Burst(999, func(int) error { return page(context.Background(), s, 42) })
	say("the first visitor closed the tab: %v", <-firstErr)
	more("the 999 who did not: "+t.String(), db.Stats())
}
