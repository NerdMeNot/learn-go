package main

import (
	"log/slog"
	"os"
)

// Token is a secret. Its LogValue method decides what any slog handler prints.
type Token string

func (Token) LogValue() slog.Value { return slog.StringValue("REDACTED") }

// User logs as a group of the fields worth seeing.
type User struct {
	ID    int
	Email string
	Token Token
}

func (u User) LogValue() slog.Value {
	return slog.GroupValue(slog.Int("id", u.ID), slog.Any("token", u.Token))
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: noTime}))
	u := User{ID: 7, Email: "ana@example.com", Token: "s3cr3t"}
	logger.Info("login", "user", u)
	logger.Info("refresh", "token", u.Token)
}

// noTime drops the time from each line, so this page's output is the same on every run.
func noTime(groups []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey && len(groups) == 0 {
		return slog.Attr{}
	}
	return a
}
