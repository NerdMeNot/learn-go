package queue

import (
	"context"
	"database/sql"
	"errors"
)

// Claim takes the oldest queued job and marks it as running. One statement
// finds it and marks it, so no other worker can claim it in between.
func Claim(ctx context.Context, db *sql.DB, worker string) (Job, error) {
	var j Job
	err := db.QueryRowContext(ctx, `
		UPDATE jobs
		SET status = 'running', worker = ?, attempts = attempts + 1
		WHERE id = (
			SELECT id FROM jobs
			WHERE status = 'queued'
			ORDER BY id
			LIMIT 1
		)
		RETURNING id, user_id, email, attempts`,
		worker,
	).Scan(&j.ID, &j.UserID, &j.Email, &j.Attempt)
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, ErrEmpty
	}
	return j, err
}
