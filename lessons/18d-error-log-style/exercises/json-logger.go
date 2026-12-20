package applog

import (
	"io"
	"log/slog"
)

// New returns a logger that writes one JSON object per line to w, drops
// records below level, and leaves out the time (for tests and for log
// collectors that add their own).
func New(w io.Writer, level slog.Leveler) *slog.Logger {
	panic("TODO: slog.NewJSONHandler with HandlerOptions{Level, ReplaceAttr}")
}

// ForRequest returns a logger that adds "request_id" to every line.
func ForRequest(logger *slog.Logger, id string) *slog.Logger {
	panic("TODO: logger.With")
}
