package redact

import "log/slog"

// Password is a secret that must never reach a log.
type Password string

// LogValue makes every slog handler print "REDACTED" for a Password.
func (p Password) LogValue() slog.Value {
	panic("TODO: return slog.StringValue of a fixed text")
}

// Account is a user's account.
type Account struct {
	Name     string
	Email    string
	Password Password
}

// LogValue logs an Account as a group with only its name.
func (a Account) LogValue() slog.Value {
	panic("TODO: slog.GroupValue with one attribute, name")
}
