package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

type User struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

var (
	ErrNoEmail    = errors.New("email is required")
	ErrEmailTaken = errors.New("that email is already registered")
	ErrNotFound   = errors.New("no such user")
)

const schema = `
CREATE TABLE IF NOT EXISTS users (
	id    INTEGER PRIMARY KEY,
	email TEXT    NOT NULL UNIQUE,
	phone TEXT    NOT NULL DEFAULT ''
)`

type Users struct {
	db *sql.DB
}

func Open(path string) (*Users, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	return &Users{db: db}, nil
}

func (s *Users) SignUp(ctx context.Context, u User) (User, error) {
	if u.Email == "" {
		return User{}, ErrNoEmail
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO users (email, phone) VALUES (?, ?)`,
		u.Email, u.Phone)
	var se *sqlite.Error
	if errors.As(err, &se) && se.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
		return User{}, ErrEmailTaken
	}
	if err != nil {
		return User{}, fmt.Errorf("insert user: %w", err)
	}
	u.ID, err = res.LastInsertId()
	return u, err
}

func (s *Users) Delete(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id)
	return err
}

func (s *Users) Find(ctx context.Context, id int64) (User, error) {
	var u User
	err := s.db.QueryRowContext(ctx,
		`SELECT id, email, phone FROM users WHERE id = ?`, id,
	).Scan(&u.ID, &u.Email, &u.Phone)
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}
