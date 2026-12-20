// What an error says to you, and what it says to a bug tracker.
package main

import (
	"fmt"
	"strings"

	"github.com/cockroachdb/errors"
)

func main() {
	err := errors.Newf("no account for %s (id %d)", "ann@example.com", 42)
	fmt.Println("Error():       ", err)
	fmt.Println("Redact():      ", errors.Redact(err))

	// Safe says "this value is fine to show".
	err = errors.Newf("no account for %s (id %d)", "ann@example.com", errors.Safe(42))
	fmt.Println("with Safe(42): ", errors.Redact(err))

	// The text Sentry would be sent, built without sending anything.
	event, _ := errors.BuildSentryReport(err)
	firstLine, _, _ := strings.Cut(event.Message, "\n")
	fmt.Println("Sentry report: ", firstLine)
}
