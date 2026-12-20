package queue

import (
	"context"
	"database/sql"
)

// Signup creates the user and queues their welcome email in one transaction:
// afterwards both rows exist, or neither does.
func Signup(ctx context.Context, db *sql.DB, email string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // does nothing once Commit has succeeded
	res, err := tx.ExecContext(ctx, `INSERT INTO users (email) VALUES (?)`, email)
	if err != nil {
		return err
	}
	userID, err := res.LastInsertId()
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO jobs (user_id, email) VALUES (?, ?)`, userID, email)
	if err != nil {
		return err
	}
	return tx.Commit()
}
