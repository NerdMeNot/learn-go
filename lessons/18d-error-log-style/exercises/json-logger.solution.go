package applog

import (
	"io"
	"log/slog"
)

// New returns a logger that writes one JSON object per line to w, drops
// records below level, and leaves out the time (for tests and for log
// collectors that add their own).
func New(w io.Writer, level slog.Leveler) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(groups) == 0 {
				return slog.Attr{}
			}
			return a
		},
	}))
}

// ForRequest returns a logger that adds "request_id" to every line.
func ForRequest(logger *slog.Logger, id string) *slog.Logger {
	return logger.With("request_id", id)
}
