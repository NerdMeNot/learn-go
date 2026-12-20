package queue

import (
	"context"
	"database/sql"
	"errors"
	"math/rand/v2"
	"time"
)

// MaxAttempts is how many times a job is tried before it goes to the dead
// letters, where a person has to look at it.
const MaxAttempts = 5

// ErrLostLease means the job's lease ran out and another worker claimed it:
// what this worker did no longer counts.
var ErrLostLease = errors.New("lease lost to another worker")

// Complete marks the job done, if it is still ours: still running, and on the
// attempt we claimed. A worker whose lease ran out changes nothing.
func Complete(ctx context.Context, db *sql.DB, j Job) error {
	return update(ctx, db, j, `UPDATE jobs SET status = 'done', locked_until = NULL
		WHERE id = ? AND attempts = ? AND status = 'running'`)
}

// Fail records a failed attempt. The job is queued again after a backoff, and
// Fail returns that wait; after MaxAttempts it goes to the dead letters
// instead, and Fail returns 0.
func Fail(ctx context.Context, db *sql.DB, j Job, cause error) (time.Duration, error) {
	if j.Attempt >= MaxAttempts {
		return 0, update(ctx, db, j, `UPDATE jobs SET status = 'dead', locked_until = NULL, last_error = ?
			WHERE id = ? AND attempts = ? AND status = 'running'`, cause.Error())
	}
	wait := Backoff(j.Attempt)
	runAt := time.Now().Add(wait).UnixMilli()
	return wait, update(ctx, db, j, `UPDATE jobs SET status = 'queued', locked_until = NULL, last_error = ?, run_at = ?
		WHERE id = ? AND attempts = ? AND status = 'running'`, cause.Error(), runAt)
}

// Backoff is the wait after a job's nth failed attempt: a random duration
// between zero and a ceiling that doubles with each attempt (100ms, 200ms,
// 400ms...) up to ten seconds. The randomness ("full jitter") spreads out jobs
// that failed together, so they don't all come back at the same moment.
func Backoff(attempt int) time.Duration {
	return rand.N(Ceiling(attempt))
}

// Ceiling is the longest wait after the nth failed attempt.
func Ceiling(attempt int) time.Duration {
	d := 100 * time.Millisecond
	for range attempt - 1 {
		d = min(2*d, 10*time.Second)
	}
	return d
}

// Release gives a job back unfinished, so another worker can take it at once
// instead of waiting for the lease to run out. The attempt doesn't count.
func Release(ctx context.Context, db *sql.DB, j Job) error {
	return update(ctx, db, j, `UPDATE jobs SET status = 'queued', locked_until = NULL, attempts = attempts - 1
		WHERE id = ? AND attempts = ? AND status = 'running'`)
}

// update runs a statement that ends with "WHERE id = ? AND attempts = ?", and
// reports ErrLostLease if it changed nothing.
func update(ctx context.Context, db *sql.DB, j Job, query string, args ...any) error {
	res, err := db.ExecContext(ctx, query, append(args, j.ID, j.Attempt)...)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return ErrLostLease
	}
	return nil
}
