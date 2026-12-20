// A new pool for every call, against one pool made once.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func lookup(ctx context.Context, pool *pgxpool.Pool) error {
	var name string
	return pool.QueryRow(ctx, `SELECT name FROM users WHERE email = $1`, "ada@example.com").Scan(&name)
}

// perCall is what you get when "connect to the database" sits inside the handler.
func perCall(ctx context.Context, url string, closePool bool) error {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return err
	}
	if closePool {
		defer pool.Close()
	}
	return lookup(ctx, pool)
}

func main() {
	log.SetFlags(0)
	ctx := context.Background()
	url := os.Getenv("DATABASE_URL")

	const n = 50
	start := time.Now()
	for i := 0; i < n; i++ {
		if err := perCall(ctx, url, true); err != nil {
			log.Fatal(err)
		}
	}
	each := time.Since(start)

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	start = time.Now()
	for i := 0; i < n; i++ {
		if err := lookup(ctx, pool); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Printf("%d calls, a pool per call: %v, one shared pool: %v\n", n,
		each.Round(time.Millisecond), time.Since(start).Round(time.Millisecond))

	// The same, but the pool is never closed.
	for i := 1; ; i++ {
		if err := perCall(ctx, url, false); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				fmt.Printf("call %d failed: %s (SQLSTATE %s)\n", i, pgErr.Message, pgErr.Code)
			} else {
				fmt.Printf("call %d failed: %v\n", i, err)
			}
			return
		}
	}
}
