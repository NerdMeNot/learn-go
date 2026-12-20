package main

import (
	"fmt"
	"log/slog"
	"os"

	"go.uber.org/automaxprocs/maxprocs"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	_, err := maxprocs.Set(maxprocs.Logger(func(format string, args ...any) {
		logger.Info(fmt.Sprintf(format, args...))
	}))
	if err != nil {
		logger.Error("setting GOMAXPROCS", "err", err)
	}

	logger.Info("service started")
}
