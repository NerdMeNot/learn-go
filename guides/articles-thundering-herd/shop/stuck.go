package main

import (
	"context"
	"fmt"
	"time"
)

// What happens when the one query everybody is sharing never comes back. The
// stand-in for a dead connection is a query for product 42 that takes an hour.
// Only the first query is stuck: the database is fine for everybody else.
func oneStuckQuery(s Store) {
	ctx := context.Background()
	var t Tally
	views := 0
	visitor := func() {
		views++
		go func() { t.add(page(ctx, s, 42)) }()
	}
	report := func(after string) {
		t.mu.Lock()
		done := t.ok
		for _, n := range t.failed {
			done += n
		}
		line := fmt.Sprintf("after %s  %4d views: %v", after, views, &t)
		t.mu.Unlock()
		if views > done {
			line += fmt.Sprintf(", still waiting %d", views-done)
		}
		more(line)
	}

	clock.Set(10, 0)
	db.Stats()
	db.SlowFor(42, time.Hour)
	visitor()
	for !db.Running(42) {
		time.Sleep(time.Millisecond)
	}
	db.SlowFor(42, 0) // only that one query is stuck
	say("product 42 needs a new price, and the query for it never comes back")

	// 200 visitors every half a second.
	for wave := 1; wave <= 5; wave++ {
		for views < wave*200 {
			visitor()
		}
		time.Sleep(500 * time.Millisecond)
		report(fmt.Sprintf("%.1fs", float64(wave)/2))
	}
	time.Sleep(5500 * time.Millisecond)
	report("8.0s")

	db.mu.Lock()
	running := db.inFlight
	db.mu.Unlock()
	queries, _, _, _ := db.Counts()
	more(fmt.Sprintf("database: %d %s, %d still running", queries, plural(queries, "query", "queries"), running))

	if p, err := db.Product(ctx, 42); err == nil {
		more(fmt.Sprintf("the same query, sent by hand: $%d.%02d", p.Price/100, p.Price%100))
	}

	last := make(chan error, 1)
	go func() { last <- page(ctx, s, 42) }()
	select {
	case err := <-last:
		more("one more visitor: " + outcome(err))
	case <-time.After(2 * time.Second):
		more("one more visitor: still waiting after 2s")
	}
}

func init() {
	// The morning from "map", with singleflight in the cache and nothing else changed.
	scenarios["again"] = func() {
		db = NewDB(1000)
		c := NewFlightCache(db, time.Hour)
		ctx := context.Background()

		clock.Set(9, 0)
		page(ctx, c, 42)
		db.Stats()

		clock.Set(9, 59)
		t := Burst(1000, func(int) error { return page(ctx, c, 42) })
		say("1000 views at once: %v", t)
		more(db.Stats())

		clock.Set(10, 0)
		t = Burst(1000, func(int) error { return page(ctx, c, 42) })
		say("1000 views at once: %v", t)
		more(db.Stats())
	}

	scenarios["stuck"] = func() {
		db = NewDB(1000)
		oneStuckQuery(NewFlightCache(db, time.Hour))
	}
	scenarios["stuck-detached"] = func() {
		db = NewDB(1000)
		oneStuckQuery(DetachedCache{NewFlightCache(db, time.Hour)})
	}
	scenarios["final-no-timeout"] = func() {
		queryTimeout = time.Hour // as good as not having the line at all
		db = NewDB(1000)
		oneStuckQuery(NewFinal(db, 50))
	}
	scenarios["final-stuck"] = func() {
		db = NewDB(1000)
		oneStuckQuery(NewFinal(db, 50))
	}
	scenarios["stuck-stale"] = func() {
		db = NewDB(1000)
		c := NewStaleCache(db, time.Hour, time.Hour)
		clock.Set(9, 0)
		page(context.Background(), c, 42) // the price was read at 9:00, so at 10:00 it is stale
		oneStuckQuery(c)
	}
}
