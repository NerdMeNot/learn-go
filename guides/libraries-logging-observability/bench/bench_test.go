// The same log line (a message and four fields, as JSON with a time, to io.Discard)
// written by slog, zap and zerolog, and by slog through zap's and zerolog's handlers.
// The Disabled benchmarks log at Debug to a logger whose level is Info.
package bench

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/zap"
	"go.uber.org/zap/exp/zapslog"
	"go.uber.org/zap/zapcore"
)

const took = 1500 * time.Microsecond

func newZap() *zap.Logger {
	enc := zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig())
	return zap.New(zapcore.NewCore(enc, zapcore.AddSync(io.Discard), zap.InfoLevel))
}

func newZerolog() zerolog.Logger {
	return zerolog.New(io.Discard).Level(zerolog.InfoLevel).With().Timestamp().Logger()
}

func BenchmarkSlogJSON(b *testing.B) {
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	for b.Loop() {
		log.Info("request", "method", "GET", "path", "/books/1", "status", 200, "took", took)
	}
}

func BenchmarkSlogJSONAttrs(b *testing.B) {
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	ctx := context.Background()
	for b.Loop() {
		log.LogAttrs(ctx, slog.LevelInfo, "request", slog.String("method", "GET"),
			slog.String("path", "/books/1"), slog.Int("status", 200), slog.Duration("took", took))
	}
}

func BenchmarkZap(b *testing.B) {
	log := newZap()
	for b.Loop() {
		log.Info("request", zap.String("method", "GET"), zap.String("path", "/books/1"),
			zap.Int("status", 200), zap.Duration("took", took))
	}
}

func BenchmarkZapSugar(b *testing.B) {
	log := newZap().Sugar()
	for b.Loop() {
		log.Infow("request", "method", "GET", "path", "/books/1", "status", 200, "took", took)
	}
}

func BenchmarkZerolog(b *testing.B) {
	log := newZerolog()
	for b.Loop() {
		log.Info().Str("method", "GET").Str("path", "/books/1").Int("status", 200).Dur("took", took).Msg("request")
	}
}

func BenchmarkSlogOverZap(b *testing.B) {
	log := slog.New(zapslog.NewHandler(newZap().Core()))
	for b.Loop() {
		log.Info("request", "method", "GET", "path", "/books/1", "status", 200, "took", took)
	}
}

func BenchmarkSlogOverZerolog(b *testing.B) {
	log := slog.New(zerolog.NewSlogHandler(newZerolog()))
	for b.Loop() {
		log.Info("request", "method", "GET", "path", "/books/1", "status", 200, "took", took)
	}
}

func BenchmarkDisabledSlog(b *testing.B) {
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	for b.Loop() {
		log.Debug("request", "method", "GET", "path", "/books/1", "status", 200, "took", took)
	}
}

func BenchmarkDisabledZap(b *testing.B) {
	log := newZap()
	for b.Loop() {
		log.Debug("request", zap.String("method", "GET"), zap.String("path", "/books/1"),
			zap.Int("status", 200), zap.Duration("took", took))
	}
}

// Check first: the fields are only built when the level is enabled.
func BenchmarkDisabledZapCheck(b *testing.B) {
	log := newZap()
	for b.Loop() {
		if ce := log.Check(zap.DebugLevel, "request"); ce != nil {
			ce.Write(zap.String("method", "GET"), zap.String("path", "/books/1"),
				zap.Int("status", 200), zap.Duration("took", took))
		}
	}
}

func BenchmarkDisabledZerolog(b *testing.B) {
	log := newZerolog()
	for b.Loop() {
		log.Debug().Str("method", "GET").Str("path", "/books/1").Int("status", 200).Dur("took", took).Msg("request")
	}
}
