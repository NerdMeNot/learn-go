// Package shop holds the types that get generated code. It can't be package main.
package shop

//go:generate go run github.com/mailru/easyjson/easyjson order.go

//easyjson:json
type Order struct {
	ID    int      `json:"id"`
	Email string   `json:"email"`
	Items []string `json:"items"`
}
