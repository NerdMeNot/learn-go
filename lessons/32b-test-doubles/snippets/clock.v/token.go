package token

import "time"

// Token is a login token that expires.
type Token struct {
	Expires time.Time
}

// Issuer makes and checks tokens. now is the clock: time.Now in the program, a fake in tests.
type Issuer struct {
	TTL time.Duration
	now func() time.Time
}

// NewIssuer returns an Issuer that uses the real clock.
func NewIssuer(ttl time.Duration) *Issuer { return &Issuer{TTL: ttl, now: time.Now} }

// Issue returns a token valid for TTL from now.
func (i *Issuer) Issue() Token { return Token{Expires: i.now().Add(i.TTL)} }

// Valid reports whether tok has not expired yet.
func (i *Issuer) Valid(tok Token) bool { return i.now().Before(tok.Expires) }
