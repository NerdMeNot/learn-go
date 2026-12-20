package users

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var ErrUserNotFound = errors.New("user not found")

type User struct {
	ID        int64
	Email     string
	Name      string
	CreatedAt time.Time
}

func GetUserByEmail(ctx context.Context, db *sql.DB, email string) (*User, error) {
	const query = `SELECT id, email, name, created_at FROM users WHERE email = $1`

	var u User
	err := db.QueryRowContext(ctx, query, email).Scan(&u.ID, &u.Email, &u.Name, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}
	return &u, nil
}
