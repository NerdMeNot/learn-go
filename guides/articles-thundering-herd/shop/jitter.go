package main

import (
	"context"
	"math/rand/v2"
	"strconv"
	"time"
)

// Version 5: DetachedCache with one line changed. Each entry lives for the TTL
// moved by up to spread either way, so products cached together expire apart.
type JitterCache struct {
	*FlightCache
	spread time.Duration
}

func (c JitterCache) Get(ctx context.Context, id int) (Product, error) {
	if p, ok := c.lookup(id); ok {
		return p, nil
	}
	ch := c.loads.DoChan(strconv.Itoa(id), func() (any, error) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		p, err := c.db.Product(ctx, id)
		if err != nil {
			return Product{}, err
		}
		c.mu.Lock()
		c.entries[id] = entry{p, clock.Now().Add(jittered(c.ttl, c.spread, id, 0))} // the changed line
		c.mu.Unlock()
		return p, nil
	})
	select {
	case r := <-ch:
		return r.Val.(Product), r.Err
	case <-ctx.Done():
		return Product{}, ctx.Err()
	}
}

// jittered returns ttl moved by a random amount between -spread and +spread.
// A service would use rand.N(2 * spread). This one seeds a generator from the
// product, the time and the instance, so the runs on this page repeat exactly.
func jittered(ttl, spread time.Duration, id, instance int) time.Duration {
	r := rand.New(rand.NewPCG(uint64(id), uint64(clock.Now().Unix()+int64(instance))))
	return ttl - spread + time.Duration(r.Int64N(int64(2*spread)))
}

func init() {
	scenarios["expiry"] = func() {
		db = NewDB(1000)
		day(DetachedCache{NewFlightCache(db, time.Hour)})
	}
	scenarios["jitter"] = func() {
		db = NewDB(1000)
		day(JitterCache{NewFlightCache(db, time.Hour), 6 * time.Minute})
	}
}

// day is two hours of a busy shop with 500 products. At 9:00 a warm-up job
// loads them all, 20 at a time. Then every minute each product is viewed once,
// all at the same instant. Only the minutes in which the database was queried
// are printed.
func day(s Store) {
	ctx := context.Background()
	clock.Set(9, 0)
	Steady(500, 20, func(i int) error { return page(ctx, s, i+1) })
	say("warm-up: %s", db.Stats())

	failed := 0
	for range 120 {
		clock.Add(time.Minute)
		t := Burst(500, func(i int) error { return page(ctx, s, i+1) })
		if stats := db.Stats(); stats != "database: 0 queries" {
			say("%s; %v", stats, t)
		}
		failed += 500 - t.ok
	}
	say("pages that failed since 9:00: %d", failed)
}
