package main

import (
	"log/slog"
	"os"
)

func main() {
	level := new(slog.LevelVar) // Info until set
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level, ReplaceAttr: noTime}))

	logger.Debug("cache miss", "key", "user:1")
	logger.Info("request", "path", "/")

	level.Set(slog.LevelDebug) // say, from a flag or a signal, while the program runs
	logger.Debug("cache miss", "key", "user:2")
	logger.Error("request failed", "path", "/cart", "status", 500)
}

// noTime drops the time from each line, so this page's output is the same on every run.
func noTime(groups []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey && len(groups) == 0 {
		return slog.Attr{}
	}
	return a
}
