package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
)

// loadConfig adds what it was doing. os.ReadFile's error already names the file.
func loadConfig(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	return data, nil
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: noTime}))

	data, err := loadConfig("app.json")
	if errors.Is(err, fs.ErrNotExist) {
		logger.Warn("using default config", "err", err)
		data = []byte("{}")
	} else if err != nil {
		logger.Error("cannot start", "err", err)
		os.Exit(1)
	}
	logger.Info("started", "config_bytes", len(data), "port", 8080)
}

// noTime drops the time from each line, so this page's output is the same on every run.
func noTime(groups []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey && len(groups) == 0 {
		return slog.Attr{}
	}
	return a
}
