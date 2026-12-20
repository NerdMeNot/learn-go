// worker takes rows out of the outbox and does them, until there are none left.
//
//	-workers 3            three at once, each with its own database connection
//	-claim select         find a row with a plain SELECT
//	-claim for-update     ... with SELECT ... FOR UPDATE
//	-claim skip-locked    ... with SELECT ... FOR UPDATE SKIP LOCKED (the default)
//	-job analytics        count the signup on the dashboard, instead of emailing it
//	-mine                 only take rows addressed to this job
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"signups/kit"
)

var (
	workers = flag.Int("workers", 1, "how many to run at once")
	claim   = flag.String("claim", "skip-locked", "select, for-update or skip-locked")
	job     = flag.String("job", "emails", "emails or analytics")
	mine    = flag.Bool("mine", false, "only take rows addressed to this job")
)

func main() {
	flag.Parse()
	db := kit.DB()
	var wg sync.WaitGroup
	for range *workers {
		wg.Go(func() {
			for {
				more, err := one(context.Background(), db)
				if err != nil {
					log.Fatal(err)
				}
				if !more {
					return
				}
			}
		})
	}
	wg.Wait()
}

func query() string {
	q := `SELECT id, email FROM outbox WHERE sent_at IS NULL`
	if *mine {
		q += ` AND for_whom = '` + map[string]string{"emails": "emails", "analytics": "analytics"}[*job] + `'`
	}
	q += ` ORDER BY id LIMIT 1`
	switch *claim {
	case "for-update":
		q += ` FOR UPDATE`
	case "skip-locked":
		q += ` FOR UPDATE SKIP LOCKED`
	}
	return q
}

func do(email string) error {
	if *job == "analytics" {
		return kit.Post("/count", email)
	}
	return kit.SendWelcome(email)
}

// one does a single row. It reports false when there was nothing to take.
func one(ctx context.Context, db *pgxpool.Pool) (bool, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var q interface {
		QueryRow(context.Context, string, ...any) pgx.Row
	} = tx
	if *claim == "select" {
		tx.Rollback(ctx) // no transaction for this one: look, send, write
		q = db
	}

	var id int64
	var email string
	err = q.QueryRow(ctx, query()).Scan(&id, &email)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	if err := do(email); err != nil {
		return false, err
	}

	const done = `UPDATE outbox SET sent_at = now() WHERE id = $1`
	if *claim == "select" {
		_, err = db.Exec(ctx, done, id)
		return true, err
	}
	if _, err = tx.Exec(ctx, done, id); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}
