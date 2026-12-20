package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/samber/oops"
)

func main() {
	// Drop the time, trace and stack trace so each line fits on a page.
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			switch a.Key {
			case "time", "trace", "stacktrace":
				return slog.Attr{}
			}
			return a
		},
	}))

	err := oops.
		In("profiles").
		Code("user_not_found").
		With("user_id", 42).
		Errorf("no such user")

	logger.Error("oops error", "err", err)

	wrapped := fmt.Errorf("GET /profile: %w", err)
	logger.Error("wrapped with fmt.Errorf", "err", wrapped)

	if oe, ok := oops.AsOops(wrapped); ok {
		logger.Error("wrapped, then AsOops", "err", oe)
	}
}
