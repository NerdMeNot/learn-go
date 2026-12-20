package main

import (
	"errors"
	"slices"
	"testing"
)

// spyMailer records every call, and fails on the call numbered failOn (1-based; 0 = never).
type spyMailer struct {
	sent   []string
	failOn int
}

func (s *spyMailer) Send(to, subject string) error {
	s.sent = append(s.sent, to)
	if len(s.sent) == s.failOn {
		return errors.New("smtp: 421 try again later")
	}
	return nil
}

func TestWelcome(t *testing.T) {
	spy := &spyMailer{}
	users := []string{"ana@example.com", "bo@example.com"}
	if err := Welcome(spy, users); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(spy.sent, users) {
		t.Errorf("sent to %q, want %q", spy.sent, users)
	}
}

func TestWelcomeStopsAtFailure(t *testing.T) {
	spy := &spyMailer{failOn: 1}
	err := Welcome(spy, []string{"ana@example.com", "bo@example.com"})
	if err == nil || len(spy.sent) != 1 {
		t.Errorf("err = %v after %d sends; want an error after 1", err, len(spy.sent))
	}
	t.Log("Welcome returned:", err)
}
