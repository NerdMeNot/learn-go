package main

import (
	"context"
	"io"
	"log/slog"
	"time"
)

// Ten copies of the shop behind a load balancer, each with its own Final
// cache, all in front of the same database. View i goes to instance i%10.
type Fleet []*Final

func NewFleet(n, maxQueries int) Fleet {
	f := make(Fleet, n)
	for i := range f {
		f[i] = NewFinal(db, maxQueries)
		f[i].instance = i
	}
	return f
}

func (f Fleet) Get(i, id int) error { return page(context.Background(), f[i%len(f)], id) }

func (f Fleet) Wait() {
	for _, c := range f {
		c.Wait()
	}
}

func init() {
	scenarios["fleet"] = func() {
		slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil))) // failed refreshes: counted below instead
		db = NewDB(1000)
		f := NewFleet(10, 50)

		clock.Set(9, 0)
		t := Burst(1000, func(i int) error { return f.Get(i, 42) })
		say("ten instances; 1000 views of product 42 at once, nothing cached: %v", t)
		more(db.Stats())

		t = Burst(5000, func(i int) error { return f.Get(i, i/10+1) })
		say("each of the 500 products viewed on each instance, at once: %v", t)
		more(db.Stats())
	}

	scenarios["fleet-split"] = func() {
		db = NewDB(1000)
		f := NewFleet(10, 10) // the database's 100 connections, split ten ways

		clock.Set(9, 0)
		t := Burst(5000, func(i int) error { return f.Get(i, i/10+1) })
		say("ten instances, at most 10 queries each; every product on every instance: %v", t)
		more(db.Stats())

		queries, busiest, failed := 0, 0, 0
		for range 120 {
			clock.Add(time.Minute)
			t := Burst(5000, func(i int) error { return f.Get(i, i/10+1) })
			f.Wait()
			q, _, _, _ := db.Counts()
			queries += q
			busiest = max(busiest, q)
			failed += 5000 - t.ok
		}
		say("since 9:00: %d views failed; %d queries, at most %d in one minute", failed, queries, busiest)
	}
}
