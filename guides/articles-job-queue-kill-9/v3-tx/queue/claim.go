package queue

import (
	"context"
	"database/sql"
	"errors"
	"sync"
)

// The worker's goroutines take turns to claim, so two of them can't take
// the same job.
var claimMu sync.Mutex

// Claim takes the oldest queued job and marks it as running, in one
// transaction.
func Claim(ctx context.Context, db *sql.DB, worker string) (Job, error) {
	claimMu.Lock()
	defer claimMu.Unlock()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Job{}, err
	}
	defer tx.Rollback()

	var j Job
	err = tx.QueryRowContext(ctx, `
		SELECT id, user_id, email, attempts FROM jobs
		WHERE status = 'queued'
		ORDER BY id
		LIMIT 1`,
	).Scan(&j.ID, &j.UserID, &j.Email, &j.Attempt)
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, ErrEmpty
	}
	if err != nil {
		return Job{}, err
	}
	j.Attempt++
	_, err = tx.ExecContext(ctx,
		`UPDATE jobs SET status = 'running', worker = ?, attempts = ? WHERE id = ?`,
		worker, j.Attempt, j.ID)
	if err != nil {
		return Job{}, err
	}
	return j, tx.Commit()
}
