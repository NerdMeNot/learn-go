package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Version 7: remember "no such product" too, for a short time, in front of
// any of the caches above.
type Negative struct {
	next Store
	ttl  time.Duration

	mu      sync.Mutex
	missing map[int]time.Time // product id -> when to ask the database again
}

func NewNegative(next Store, ttl time.Duration) *Negative {
	return &Negative{next: next, ttl: ttl, missing: map[int]time.Time{}}
}

func (n *Negative) Get(ctx context.Context, id int) (Product, error) {
	n.mu.Lock()
	until, ok := n.missing[id]
	n.mu.Unlock()
	if ok && clock.Now().Before(until) {
		return Product{}, sql.ErrNoRows
	}
	p, err := n.next.Get(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		n.mu.Lock()
		n.missing[id] = clock.Now().Add(n.ttl)
		n.mu.Unlock()
	}
	return p, err
}

func (n *Negative) Len() int { n.mu.Lock(); defer n.mu.Unlock(); return len(n.missing) }

func init() {
	scenarios["negative"] = func() {
		db = NewDB(1000)
		ctx := context.Background()
		clock.Set(10, 0)

		// A crawler follows an old link, one request after another: nothing to coalesce.
		c := JitterCache{NewFlightCache(db, time.Hour), 6 * time.Minute}
		t := Steady(1000, 1, func(int) error { return page(ctx, c, 404404) })
		say("1000 views of product 404404, which does not exist: %v", t)
		more(db.Stats())

		n := NewNegative(c, time.Minute)
		t = Steady(1000, 1, func(int) error { return page(ctx, n, 404404) })
		say("the same, with \"not found\" remembered for a minute: %v", t)
		more(db.Stats())

		clock.Add(10 * time.Second)
		db.Set(Product{ID: 404404, Name: "Product 404404", Price: 999})
		say("product 404404 is created")
		clock.Add(20 * time.Second)
		say("view: %v", outcome(page(ctx, n, 404404)))
		clock.Add(40 * time.Second)
		say("view: %v", outcome(page(ctx, n, 404404)))
		more(db.Stats())

		clock.Set(11, 0)
		t = Steady(1000, 1, func(i int) error { return page(ctx, n, 500000+i) })
		say("1000 views of 1000 different products that do not exist: %v", t)
		more(db.Stats(), fmt.Sprintf("ids remembered as missing: %d", n.Len()))
	}
}

func outcome(err error) string {
	if err != nil {
		return err.Error()
	}
	return "served"
}
