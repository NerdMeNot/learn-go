// The same error, logged three ways.
package main

import (
	"log/slog"
	"os"

	"github.com/cockroachdb/errors"
)

func noTime(_ []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return a
}

func main() {
	err := errors.WithHint(errors.New("disk full"), "free some space and try again")
	opts := &slog.HandlerOptions{ReplaceAttr: noTime}

	text := slog.New(slog.NewTextHandler(os.Stdout, opts))
	text.Error("save failed", "err", err)

	jsonLog := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	jsonLog.Error("save failed", "err", err)

	text.Error("save failed", "err", err.Error())
}
