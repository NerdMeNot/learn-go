// Two sentinel errors with the same message: the standard library says they are
// different, cockroachdb/errors says they are the same.
package main

import (
	stderrors "errors"
	"fmt"

	"github.com/cockroachdb/errors"
)

// Two packages, each with its own "not found".
var (
	ErrUserNotFound  = errors.New("not found")
	ErrOrderNotFound = errors.New("not found")
)

var (
	StdUserNotFound  = stderrors.New("not found")
	StdOrderNotFound = stderrors.New("not found")
)

func main() {
	err := errors.Wrap(ErrUserNotFound, "loading user 7")
	fmt.Println("cockroachdb/errors")
	fmt.Println("  is a user error: ", errors.Is(err, ErrUserNotFound))
	fmt.Println("  is an order error:", errors.Is(err, ErrOrderNotFound))

	std := fmt.Errorf("loading user 7: %w", StdUserNotFound)
	fmt.Println("standard library")
	fmt.Println("  is a user error: ", stderrors.Is(std, StdUserNotFound))
	fmt.Println("  is an order error:", stderrors.Is(std, StdOrderNotFound))

	// Different messages are different errors, of course.
	errOrderGone := errors.New("order not found")
	fmt.Println("with another message")
	fmt.Println("  is an order error:", errors.Is(err, errOrderGone))
}
