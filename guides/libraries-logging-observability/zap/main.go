// zap: the typed Logger, the SugaredLogger, and zapslog, the handler that lets slog
// write through zap.
package main

import (
	"errors"
	"log/slog"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/exp/zapslog"
)

func main() {
	cfg := zap.NewProductionConfig()
	cfg.EncoderConfig.TimeKey = "" // no time, so the output is the same on every run
	cfg.DisableCaller = true       // and no "caller": the runner's folder name, not yours
	cfg.OutputPaths = []string{"stdout"}
	logger, err := cfg.Build()
	if err != nil {
		panic(err)
	}
	defer logger.Sync() // flushes anything buffered

	// Logger: a typed field per value.
	logger.Info("server started", zap.Int("port", 8080), zap.Bool("tls", false))
	req := logger.With(zap.String("request_id", "r-42"))
	req.Info("request", zap.String("method", "GET"), zap.Duration("took", 1500*time.Microsecond))
	logger.Error("save failed", zap.Error(errors.New("disk full")))
	logger.Debug("not printed: the production config's level is Info")

	// SugaredLogger: key-value pairs as ...any, and printf-style.
	sugar := logger.Sugar()
	sugar.Infow("login", "user_id", 7, "admin", true)
	sugar.Infof("%d books in stock", 42)

	// slog's API, zap's encoder and outputs underneath.
	log := slog.New(zapslog.NewHandler(logger.Core()))
	log.Info("through slog", "port", 8080, slog.Group("http", "method", "GET"))
}
