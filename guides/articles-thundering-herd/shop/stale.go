package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"
)

// Version 6: stale-while-revalidate. An entry has two times. Until fresh, it
// is served as it is. Between fresh and expires it is still served, at once,
// and the first request to see it starts one refresh in the background. Only
// after expires does a request wait for the database.
type StaleCache struct {
	db           *DB
	fresh, stale time.Duration // fresh for this long, then usable for this much longer

	mu         sync.Mutex
	entries    map[int]staleEntry
	loads      singleflight.Group
	background sync.WaitGroup // refreshes in flight
	failures   atomic.Int64   // refreshes that failed
}

type staleEntry struct {
	p              Product
	fresh, expires time.Time
	refreshing     bool
}

func NewStaleCache(db *DB, fresh, stale time.Duration) *StaleCache {
	return &StaleCache{db: db, fresh: fresh, stale: stale, entries: map[int]staleEntry{}}
}

func (c *StaleCache) Get(ctx context.Context, id int) (Product, error) {
	now := clock.Now()
	c.mu.Lock()
	e, ok := c.entries[id]
	if ok && now.Before(e.expires) {
		if !now.Before(e.fresh) && !e.refreshing {
			e.refreshing = true // one refresh per product, however many requests see it
			c.entries[id] = e
			c.background.Go(func() { c.refresh(id) })
		}
		c.mu.Unlock()
		return e.p, nil // fresh, or stale and being refreshed
	}
	c.mu.Unlock()

	ch := c.loads.DoChan(strconv.Itoa(id), func() (any, error) { return c.load(id) })
	select {
	case r := <-ch:
		return r.Val.(Product), r.Err
	case <-ctx.Done():
		return Product{}, ctx.Err()
	}
}

func (c *StaleCache) refresh(id int) {
	if _, err := c.load(id); err != nil {
		c.failures.Add(1) // a service would log it and count it in a metric
		c.mu.Lock()
		if e, ok := c.entries[id]; ok {
			e.refreshing = false // the next request tries again
			c.entries[id] = e
		}
		c.mu.Unlock()
	}
}

// load queries the database under a context of its own, and stores the result.
func (c *StaleCache) load(id int) (Product, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	p, err := c.db.Product(ctx, id)
	if err != nil {
		return Product{}, err
	}
	now := clock.Now()
	c.mu.Lock()
	c.entries[id] = staleEntry{p: p, fresh: now.Add(c.fresh), expires: now.Add(c.fresh + c.stale)}
	c.mu.Unlock()
	return p, nil
}

// Wait waits for the refreshes in flight, as a server would when it shuts down.
func (c *StaleCache) Wait() { c.background.Wait() }

func init() {
	scenarios["stale"] = func() {
		db = NewDB(1000)
		c := NewStaleCache(db, time.Hour, time.Hour)
		ctx := context.Background()
		view := func() string {
			p, err := c.Get(ctx, 42)
			if err != nil {
				return err.Error()
			}
			s := fmt.Sprintf("$%d.%02d, read at %s", p.Price/100, p.Price%100, p.ReadAt.Format("15:04"))
			if clock.Now().Sub(p.ReadAt) >= c.fresh {
				s += " (stale)"
			}
			return s
		}

		clock.Set(9, 0)
		say("first view: %s", view())
		more(db.Stats())

		clock.Set(10, 0)
		served := servedBeforeRefresh(c, 42, 1000)
		say("1000 views at once, an hour later: %d served before the refresh query finished", served)
		c.Wait()
		more(db.Stats())

		clock.Set(10, 20)
		db.Set(Product{ID: 42, Name: "Product 42", Price: 2499})
		say("the price changes in the database to $24.99")
		clock.Set(10, 59)
		say("view: %s", view())
		clock.Set(11, 0)
		say("view: %s", view())
		c.Wait()
		say("view: %s", view())
		more(db.Stats())

		clock.Set(12, 0)
		db.Down(errors.New("connection refused"))
		say("the database goes down")
		readAt := map[string]int{}
		for range 60 {
			if p, err := c.Get(ctx, 42); err == nil {
				readAt[p.ReadAt.Format("15:04")]++
			}
			c.Wait()
			clock.Add(time.Minute)
		}
		say("views from 12:00 to 12:59, one a minute:")
		for _, at := range slices.Sorted(maps.Keys(readAt)) {
			more(fmt.Sprintf("%d served, read at %s", readAt[at], at))
		}
		more(fmt.Sprintf("refreshes that failed: %d", c.failures.Load()))
		say("view: %s", view())
		more(db.Stats())
	}
}

// servedBeforeRefresh makes product id's query slow, sends n views of it at
// once, and counts the views served before any query for it had finished.
func servedBeforeRefresh(s Store, id, n int) int {
	db.SlowFor(id, time.Second)
	defer db.SlowFor(id, 0)
	before := db.Finished()
	var mu sync.Mutex
	served := 0
	Burst(n, func(int) error {
		_, err := s.Get(context.Background(), id)
		if err == nil && db.Finished() == before {
			mu.Lock()
			served++
			mu.Unlock()
		}
		return err
	})
	return served
}
