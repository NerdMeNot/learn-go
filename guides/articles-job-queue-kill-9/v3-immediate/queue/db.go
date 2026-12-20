// Package queue keeps the welcome-email jobs in SQLite.
package queue

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

// Open opens the database at path. Every connection in the pool waits up to
// five seconds for a lock instead of failing at once, and uses the
// write-ahead log, so reading doesn't block writing. Every transaction starts
// with BEGIN IMMEDIATE: it takes the write lock before its first statement.
func Open(path string) (*sql.DB, error) {
	return sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_txlock=immediate")
}

// Create makes the tables if they don't exist yet.
func Create(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, schema)
	return err
}

type Job struct {
	ID, UserID int64
	Email      string
	Attempt    int // 1 the first time the job is claimed, 2 the second...
}

// ErrEmpty means no job is ready to claim.
var ErrEmpty = errors.New("no job ready")

// Pending counts the jobs that aren't finished: queued, or claimed by a worker.
func Pending(ctx context.Context, db *sql.DB) (int, error) {
	var n int
	err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM jobs WHERE status IN ('queued', 'running')`).Scan(&n)
	return n, err
}
