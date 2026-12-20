package main

import (
	"log/slog"
	"os"
)

func main() {
	base := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: noTime}))

	// With adds attributes to every line the new logger writes.
	reqLog := base.With("request_id", "r-81", "user", "ana")
	reqLog.Info("cart loaded", "items", 3)
	reqLog.Info("payment sent", "amount", 19.99)

	// WithGroup puts the attributes that follow under one key.
	dbLog := reqLog.WithGroup("db")
	dbLog.Info("query", "table", "orders", "ms", 4)
}

// noTime drops the time from each line, so this page's output is the same on every run.
func noTime(groups []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey && len(groups) == 0 {
		return slog.Attr{}
	}
	return a
}
