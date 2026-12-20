package main

import (
	"log/slog"
	"os"

	_ "go.uber.org/automaxprocs"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("service started")
}
