package main

import (
	"fmt"
	"log/slog"
)

func main() {
	// Fields by position: correct today, wrong or broken when slog adds a field.
	opts := slog.HandlerOptions{false, slog.LevelDebug, nil}
	fmt.Println("level:", opts.Level)
}
