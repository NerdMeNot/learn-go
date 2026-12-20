package main

import (
	"context"
	"strconv"
	"time"
)

// Version 4: the same cache, but the shared query no longer belongs to the
// first caller. It runs under a context of its own, and each caller waits for
// it only as long as its own request lasts.
type DetachedCache struct{ *FlightCache }

func (c DetachedCache) Get(ctx context.Context, id int) (Product, error) {
	if p, ok := c.lookup(id); ok {
		return p, nil
	}
	ch := c.loads.DoChan(strconv.Itoa(id), func() (any, error) {
		// Keep ctx's values (trace IDs), drop its cancellation, add a deadline.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		return c.load(ctx, id)
	})
	select {
	case r := <-ch:
		return r.Val.(Product), r.Err
	case <-ctx.Done():
		return Product{}, ctx.Err() // this caller gives up; the query goes on
	}
}

func init() {
	scenarios["detached"] = func() {
		db = NewDB(1000)
		c := DetachedCache{NewFlightCache(db, time.Hour)}
		cancelOneThenBurst(c)
	}
}
