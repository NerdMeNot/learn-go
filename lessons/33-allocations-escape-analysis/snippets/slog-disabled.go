package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"testing"
)

var id = 1000

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil)) // Info and above
	ctx := context.Background()
	fmt.Println("Debug with key-value pairs:", testing.AllocsPerRun(1000, func() {
		id++
		logger.Debug("processing order", "id", id)
	}))
	fmt.Println("DebugContext with an Attr: ", testing.AllocsPerRun(1000, func() {
		id++
		logger.DebugContext(ctx, "processing order", slog.Int("id", id))
	}))
	fmt.Println("LogAttrs with an Attr:     ", testing.AllocsPerRun(1000, func() {
		id++
		logger.LogAttrs(ctx, slog.LevelDebug, "processing order", slog.Int("id", id))
	}))
	fmt.Println("Enabled check first:       ", testing.AllocsPerRun(1000, func() {
		id++
		if logger.Enabled(ctx, slog.LevelDebug) {
			logger.Debug("processing order", "id", id)
		}
	}))
}
