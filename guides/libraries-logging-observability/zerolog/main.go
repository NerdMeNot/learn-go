// zerolog: a chain per event that ends in Msg, and zerolog's own slog handler.
package main

import (
	"errors"
	"log/slog"
	"os"
	"time"

	"github.com/rs/zerolog"
)

func main() {
	// zerolog.New adds no time; .With().Timestamp() adds one to every event. The clock is
	// fixed here so that the output is the same on every run; leave TimestampFunc alone.
	zerolog.TimestampFunc = func() time.Time { return time.Date(2026, 11, 29, 9, 30, 0, 0, time.UTC) }
	logger := zerolog.New(os.Stdout).Level(zerolog.InfoLevel).With().Timestamp().Logger()

	logger.Info().Int("port", 8080).Bool("tls", false).Msg("server started")
	req := logger.With().Str("request_id", "r-42").Logger()
	req.Info().Str("method", "GET").Dur("took", 1500*time.Microsecond).Msg("request")
	logger.Error().Err(errors.New("disk full")).Msg("save failed")
	logger.Debug().Msg("not printed: the logger's level is Info")

	// slog's API, zerolog underneath (zerolog.NewSlogHandler, in zerolog since v1.35.0).
	log := slog.New(zerolog.NewSlogHandler(logger))
	log.Info("through slog", "port", 8080, slog.Group("http", "method", "GET"))
}
