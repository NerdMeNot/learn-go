package main

import (
	"log/slog"
	"os"
)

func main() {
	opts := &slog.HandlerOptions{ReplaceAttr: noTime}
	text := slog.New(slog.NewTextHandler(os.Stdout, opts))
	json := slog.New(slog.NewJSONHandler(os.Stdout, opts))

	text.Info("order placed", "order_id", 1042, "total", 19.99, "user", "ana lee")
	json.Info("order placed", "order_id", 1042, "total", 19.99, "user", "ana lee")
	json.Warn("slow request", slog.String("path", "/cart"), slog.Int("ms", 1500))
}

// noTime drops the time from each line, so this page's output is the same on every run.
func noTime(groups []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey && len(groups) == 0 {
		return slog.Attr{}
	}
	return a
}
