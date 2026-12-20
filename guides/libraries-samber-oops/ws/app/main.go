package main

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/samber/oops"
)

// findUser stands in for a database call that found nothing.
func findUser(id int) error {
	return sql.ErrNoRows
}

func loadProfile(id int) error {
	return oops.
		In("profiles").
		Tags("database").
		Code("user_not_found").
		Hint("The account may have been deleted. Check deleted_at.").
		With("user_id", id).
		Wrapf(findUser(id), "load profile")
}

func handleRequest(id int) error {
	return oops.
		Trace("req-8123").
		Public("We couldn't find that account.").
		Wrapf(loadProfile(id), "GET /profile")
}

func main() {
	err := handleRequest(42)
	fmt.Println("message:", err)
	fmt.Println("still an ErrNoRows:", errors.Is(err, sql.ErrNoRows))

	oe, ok := oops.AsOops(err)
	if !ok {
		return
	}
	fmt.Println("code:", oe.Code())
	fmt.Println("domain:", oe.Domain())
	fmt.Println("tags:", oe.Tags())
	fmt.Println("context:", oe.Context())
	fmt.Println("hint:", oe.Hint())
	fmt.Println("trace:", oe.Trace())
	fmt.Println("public:", oe.Public())
}
