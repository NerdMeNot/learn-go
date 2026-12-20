package main

import (
	"fmt"
	"log/slog"
	"os"
)

var logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: noTime}))

// The layers only add context and return. One place, at the top, logs.
func readConfig(path string) error {
	_, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}
	return nil
}

func setup() error {
	if err := readConfig("app.json"); err != nil {
		return fmt.Errorf("setup: %w", err)
	}
	return nil
}

func main() {
	if err := setup(); err != nil {
		logger.Error("cannot start", "err", err)
	}
}

// noTime drops the time from each line, so this page's output is the same on every run.
func noTime(groups []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey && len(groups) == 0 {
		return slog.Attr{}
	}
	return a
}
