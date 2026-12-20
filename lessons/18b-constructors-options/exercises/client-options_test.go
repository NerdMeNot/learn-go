package client

import (
	"errors"
	"testing"
	"time"
)

func TestDefaults(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if c.Timeout() != 10*time.Second || c.Retries() != 3 {
		t.Errorf("New() = %v, %d retries; want 10s, 3", c.Timeout(), c.Retries())
	}
}

// Zero retries is a real choice, not "unset": it must not turn back into 3.
func TestZeroRetries(t *testing.T) {
	c, err := New(WithRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	if c.Retries() != 0 {
		t.Errorf("WithRetries(0): got %d retries, want 0", c.Retries())
	}
	if c.Timeout() != 10*time.Second {
		t.Errorf("WithRetries(0) changed the timeout to %v", c.Timeout())
	}
}

// Options apply in order, so a later one wins.
func TestLaterWins(t *testing.T) {
	c, err := New(WithTimeout(time.Second), WithTimeout(2*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if c.Timeout() != 2*time.Second {
		t.Errorf("got %v, want 2s", c.Timeout())
	}
}

func TestBadValues(t *testing.T) {
	if c, err := New(WithRetries(-1)); !errors.Is(err, errBadRetries) || c != nil {
		t.Errorf("WithRetries(-1): got %v, %v; want nil, errBadRetries", c, err)
	}
	if c, err := New(WithTimeout(0)); err == nil || c != nil {
		t.Errorf("WithTimeout(0): got %v, %v; want nil and an error", c, err)
	}
}
