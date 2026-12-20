package queue

import (
	"context"
	"database/sql"
)

// Complete marks the job done.
func Complete(ctx context.Context, db *sql.DB, j Job) error {
	_, err := db.ExecContext(ctx, `UPDATE jobs SET status = 'done' WHERE id = ?`, j.ID)
	return err
}

// Fail marks the job failed, with the reason.
func Fail(ctx context.Context, db *sql.DB, j Job, cause error) error {
	_, err := db.ExecContext(ctx,
		`UPDATE jobs SET status = 'failed', last_error = ? WHERE id = ?`, cause.Error(), j.ID)
	return err
}
