package queue

import (
	"context"
	"database/sql"
	"errors"
)

// ErrLostLease means the job's lease ran out and another worker claimed it:
// what this worker did no longer counts.
var ErrLostLease = errors.New("lease lost to another worker")

// Complete marks the job done, if it is still ours: still running, and on the
// attempt we claimed. A worker whose lease ran out changes nothing.
func Complete(ctx context.Context, db *sql.DB, j Job) error {
	return update(ctx, db, j, `UPDATE jobs SET status = 'done', locked_until = NULL
		WHERE id = ? AND attempts = ? AND status = 'running'`)
}

// Fail marks the job failed, with the reason, if it is still ours.
func Fail(ctx context.Context, db *sql.DB, j Job, cause error) error {
	return update(ctx, db, j, `UPDATE jobs SET status = 'failed', locked_until = NULL, last_error = ?
		WHERE id = ? AND attempts = ? AND status = 'running'`, cause.Error())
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
