package main

import (
	"database/sql"
	"fmt"

	"github.com/samber/oops"
)

func main() {
	inner := oops.
		In("profiles").
		Code("user_not_found").
		With("user_id", 42).
		Wrapf(sql.ErrNoRows, "load profile")

	err := oops.
		Trace("req-8123").
		Wrapf(inner, "GET /profile")

	fmt.Printf("%+v\n", err)
}
