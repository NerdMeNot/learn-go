// listener is a worker that sleeps until Postgres tells it there's something to do.
//
//	listener                 look in the outbox only when a NOTIFY arrives
//	listener -look-anyway    also look on startup, and every 10 seconds
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"signups/kit"
)

func main() {
	lookAnyway := flag.Bool("look-anyway", false, "also look on startup and every 10 seconds")
	flag.Parse()
	ctx := context.Background()
	db := kit.DB()

	conn, err := db.Acquire(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `LISTEN outbox`); err != nil {
		log.Fatal(err)
	}
	fmt.Println("listening for signups")

	if *lookAnyway {
		sendAll(ctx, db)
	}
	for {
		wait, cancel := context.WithTimeout(ctx, 10*time.Second)
		_, err := conn.Conn().WaitForNotification(wait)
		cancel()

		rang := err == nil
		if err != nil && !errors.Is(err, context.DeadlineExceeded) {
			log.Fatal(err)
		}
		if rang || *lookAnyway {
			sendAll(ctx, db)
		}
	}
}

// sendAll emails everybody who's waiting in the outbox.
func sendAll(ctx context.Context, db *pgxpool.Pool) {
	for {
		more, err := sendOne(ctx, db)
		if err != nil {
			log.Fatal(err)
		}
		if !more {
			return
		}
	}
}

func sendOne(ctx context.Context, db *pgxpool.Pool) (bool, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var id int64
	var email string
	err = tx.QueryRow(ctx, `
		SELECT id, email FROM outbox
		WHERE sent_at IS NULL
		ORDER BY id LIMIT 1
		FOR UPDATE SKIP LOCKED`).Scan(&id, &email)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := kit.SendWelcome(email); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, `UPDATE outbox SET sent_at = now() WHERE id = $1`, id); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}
