// Rows that are never closed keep their connection. A pool of two makes it show quickly.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// hasEmail returns early, in the middle of the loop. Without the deferred Close,
// rows is never closed and its connection never goes back to the pool.
func hasEmail(ctx context.Context, pool *pgxpool.Pool, want string, closeRows bool) (bool, error) {
	rows, err := pool.Query(ctx, `SELECT email FROM users ORDER BY id`)
	if err != nil {
		return false, err
	}
	if closeRows {
		defer rows.Close()
	}
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			return false, err
		}
		if email == want {
			return true, nil
		}
	}
	return false, rows.Err()
}

func try(closeRows bool) *pgxpool.Pool {
	cfg, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	cfg.MaxConns = 2
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("closeRows:", closeRows)
	for i := 1; i <= 4; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		found, err := hasEmail(ctx, pool, "ada@example.com", closeRows)
		cancel()
		fmt.Printf("  call %d: found=%t err=%v (connections in use: %d of 2)\n", i, found, err, pool.Stat().AcquiredConns())
	}
	return pool
}

func main() {
	log.SetFlags(0)
	try(false) // no pool.Close here: it would wait for the connections that never came back
	try(true).Close()
}
