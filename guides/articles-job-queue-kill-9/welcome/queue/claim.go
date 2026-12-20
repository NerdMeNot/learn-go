package queue

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Lease is how long a claimed job belongs to its worker. A worker that hasn't
// finished by then is presumed dead, and the job can be claimed again.
const Lease = 3 * time.Second

// Claim takes the next job that is ready: queued and due, or running on a
// lease that has run out, the one that has been due longest first. One
// statement finds it and marks it as ours, so no other worker can claim it in
// between.
func Claim(ctx context.Context, db *sql.DB, worker string) (Job, error) {
	now := time.Now()
	var j Job
	err := db.QueryRowContext(ctx, `
		UPDATE jobs
		SET status = 'running', worker = ?, attempts = attempts + 1, locked_until = ?
		WHERE id = (
			SELECT id FROM jobs
			WHERE (status = 'queued' AND run_at <= ?)
			   OR (status = 'running' AND locked_until < ?)
			ORDER BY run_at, id
			LIMIT 1
		)
		RETURNING id, user_id, email, attempts`,
		worker, now.Add(Lease).UnixMilli(), now.UnixMilli(), now.UnixMilli(),
	).Scan(&j.ID, &j.UserID, &j.Email, &j.Attempt)
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, ErrEmpty
	}
	return j, err
}
