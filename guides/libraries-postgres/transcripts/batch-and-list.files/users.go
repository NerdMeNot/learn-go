package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// User is a row of the users table. For new users, ID is ignored:
// the database assigns it.
type User struct {
	ID    int64
	Email string
	Name  string
}

// CreateUsers inserts all of the users in one transaction. If any insert
// fails (for example, on a duplicate email), none of them are saved.
func CreateUsers(ctx context.Context, conn *pgx.Conn, users []User) error {
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		for _, u := range users {
			_, err := tx.Exec(ctx,
				"INSERT INTO users (email, name) VALUES ($1, $2)",
				u.Email, u.Name)
			if err != nil {
				return fmt.Errorf("create user %q: %w", u.Email, err)
			}
		}
		return nil
	})
}

// FindUsersByNamePrefix returns every user whose name starts with prefix,
// ordered by name. The match is case-sensitive and literal (% and _ are not
// wildcards). An empty prefix matches all users.
func FindUsersByNamePrefix(ctx context.Context, conn *pgx.Conn, prefix string) ([]User, error) {
	rows, err := conn.Query(ctx,
		"SELECT id, email, name FROM users WHERE starts_with(name, $1) ORDER BY name, id",
		prefix)
	if err != nil {
		return nil, fmt.Errorf("find users with prefix %q: %w", prefix, err)
	}
	users, err := pgx.CollectRows(rows, pgx.RowToStructByName[User])
	if err != nil {
		return nil, fmt.Errorf("find users with prefix %q: %w", prefix, err)
	}
	return users, nil
}
