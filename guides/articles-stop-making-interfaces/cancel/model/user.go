package model

import "errors"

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
