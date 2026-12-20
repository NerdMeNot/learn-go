// The standard library's structured logger, log/slog: two handlers, fields added once with
// With, groups, a type that decides how it is logged, and levels.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"
	"time"
)

// Token is a secret. Its LogValue method makes every handler print it redacted.
type Token string

func (Token) LogValue() slog.Value { return slog.StringValue("REDACTED") }

type User struct {
	ID    int
	Email string
}

// LogValue decides what a User looks like in a log line: its id and the email's domain.
func (u User) LogValue() slog.Value {
	_, domain, _ := strings.Cut(u.Email, "@")
	return slog.GroupValue(slog.Int("id", u.ID), slog.String("domain", domain))
}

// noTime is a ReplaceAttr function: it drops the time, so this page's output is the same
// on every run. Leave the time in for real logs.
func noTime(groups []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey && len(groups) == 0 {
		return slog.Attr{}
	}
	return a
}

func main() {
	opts := &slog.HandlerOptions{ReplaceAttr: noTime}

	text := slog.New(slog.NewTextHandler(os.Stdout, opts))
	text.Info("server started", "port", 8080, "tls", false)

	log := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	log.Info("server started", "port", 8080, "tls", false)

	// With adds fields to every line; WithGroup nests the fields that come after it.
	req := log.With("request_id", "r-42").WithGroup("http")
	req.Info("request", "method", "GET", "path", "/books/1", "status", 200)

	// LogValuer: the type decides how it is logged, whichever handler prints it.
	u := User{ID: 7, Email: "ana@example.com"}
	log.Info("login", "user", u, "token", Token("s3cret"))

	log.Error("save failed", "err", errors.New("disk full"))
	log.Debug("not printed: the handler's level is Info unless you set one")

	// A level per handler, and LogAttrs with typed attributes.
	var level slog.LevelVar // a level that can be changed while the program runs
	level.Set(slog.LevelDebug)
	debug := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: &level, ReplaceAttr: noTime}))
	debug.LogAttrs(context.Background(), slog.LevelDebug, "cache miss",
		slog.String("key", "book:1"), slog.Duration("took", 1500*time.Microsecond))
	level.Set(slog.LevelWarn)
	debug.Info("not printed: the level is Warn now")
}
