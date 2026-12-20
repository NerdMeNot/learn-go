package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"
)

func init() {
	scenarios["final"] = func() {
		db = NewDB(1000)
		f := NewFinal(db, 50)
		finalDay(f, f.Wait)
	}
	scenarios["final-cancel"] = func() {
		db = NewDB(1000)
		cancelOneThenBurst(NewFinal(db, 50))
	}
	scenarios["final-error"] = func() {
		// otter logs a failed refresh through slog.Default; drop the time so runs compare.
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
				if a.Key == slog.TimeKey {
					return slog.Attr{}
				}
				return a
			},
		})))
		db = NewDB(1000)
		f := NewFinal(db, 50)
		ctx := context.Background()
		clock.Set(10, 0)
		db.FailNext(42, errors.New("connection reset by peer"))
		t := Burst(1000, func(int) error { return page(ctx, f, 42) })
		say("one query fails; 1000 views of product 42 at once, nothing cached: %v", t)
		more(db.Stats())

		clock.Add(time.Second)
		t = Burst(1000, func(int) error { return page(ctx, f, 42) })
		say("one second later, 1000 more: %v", t)
		more(db.Stats())

		clock.Set(11, 0) // 42 is cached since 10:00:01 and due for a refresh
		db.FailNext(42, errors.New("connection reset by peer"))
		t = Burst(1000, func(int) error { return page(ctx, f, 42) })
		f.Wait()
		say("the refresh fails; 1000 views of product 42 at once: %v", t)
		more(db.Stats())
	}
}

// finalDay is the shop's worst morning, through one Store: at 9:00, with
// nothing cached, every product is viewed at once, and so are 1000 views of
// product 42 and 1000 of a product that does not exist. Then for two hours
// every product is viewed once a minute, all at the same instant, and at
// 10:00 the 2000 extra views come again. wait lets background refreshes
// finish before the clock moves on.
func finalDay(s Store, wait func()) {
	ctx := context.Background()
	var mu sync.Mutex
	var oldest time.Duration
	notFound := 0
	view := func(i int) error {
		id := i + 1
		switch {
		case i >= 1500:
			id = 404404
		case i >= 500:
			id = 42
		}
		p, err := s.Get(ctx, id)
		mu.Lock()
		defer mu.Unlock()
		if errors.Is(err, sql.ErrNoRows) {
			notFound++ // a 404 page is a correct answer
			return nil
		}
		if err == nil {
			oldest = max(oldest, clock.Now().Sub(p.ReadAt))
		}
		return err
	}

	clock.Set(9, 0)
	t := Burst(2500, view)
	wait()
	say("nothing cached; 2500 views at once: %v (%d of them \"not found\")", t, notFound)
	more(db.Stats())

	var failed, views, queries, refused, peak, busiest int
	for range 120 {
		clock.Add(time.Minute)
		n := 500
		if hhmm() == "10:00" {
			n = 2500
		}
		t := Burst(n, view)
		wait()
		q, r, p, _ := db.Counts()
		views += n
		failed += n - t.ok
		queries += q
		refused += r
		peak = max(peak, p)
		busiest = max(busiest, q)
	}
	say("since 9:00: %d views, %d failed", views, failed)
	more(fmt.Sprintf("database: %d queries, %d refused, at most %d at once, at most %d in one minute",
		queries, refused, peak, busiest))
	more(fmt.Sprintf("the oldest product anyone was shown had been read %v before", oldest))
}
