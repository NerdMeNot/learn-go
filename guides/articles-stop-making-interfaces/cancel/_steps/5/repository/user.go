package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"signup/model"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

type UserRepository interface {
	// Create saves u and returns its ID.
	// It returns model.ErrEmailTaken if the email is already registered.
	Create(ctx context.Context, u model.User) (int64, error)

	// Get returns model.ErrNotFound if there's no user with that ID.
	Get(ctx context.Context, id int64) (model.User, error)

	Delete(ctx context.Context, id int64) error
}

const schema = `
CREATE TABLE IF NOT EXISTS users (
	id    INTEGER PRIMARY KEY,
	email TEXT    NOT NULL UNIQUE,
	phone TEXT    NOT NULL DEFAULT ''
)`

type sqliteRepository struct {
	db *sql.DB
}

func NewSQLite(path string) (UserRepository, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	return &sqliteRepository{db: db}, nil
}

func (r *sqliteRepository) Create(ctx context.Context, u model.User) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO users (email, phone) VALUES (?, ?)`,
		u.Email, u.Phone)
	var se *sqlite.Error
	if errors.As(err, &se) && se.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
		return 0, model.ErrEmailTaken
	}
	if err != nil {
		return 0, fmt.Errorf("insert user: %w", err)
	}
	return res.LastInsertId()
}

func (r *sqliteRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id)
	return err
}

func (r *sqliteRepository) Get(ctx context.Context, id int64) (model.User, error) {
	var u model.User
	err := r.db.QueryRowContext(ctx,
		`SELECT id, email, phone FROM users WHERE id = ?`, id,
	).Scan(&u.ID, &u.Email, &u.Phone)
	if errors.Is(err, sql.ErrNoRows) {
		return u, model.ErrNotFound
	}
	return u, err
}
