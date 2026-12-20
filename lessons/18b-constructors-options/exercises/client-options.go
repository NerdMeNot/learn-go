package client

import (
	"errors"
	"time"
)

type Client struct {
	timeout time.Duration
	retries int
}

func (c *Client) Timeout() time.Duration { return c.timeout }
func (c *Client) Retries() int           { return c.retries }

// An Option changes a Client while New builds it, and can reject a bad value.
type Option func(*Client) error

var errBadRetries = errors.New("retries cannot be negative")

// WithTimeout sets the timeout. It must be positive.
func WithTimeout(d time.Duration) Option {
	panic("TODO: return a func(*Client) error that checks d > 0 and sets c.timeout")
}

// WithRetries sets the number of retries. 0 is allowed and means "never retry".
func WithRetries(n int) Option {
	panic("TODO: return a func(*Client) error that rejects n < 0 with errBadRetries")
}

// New makes a Client with a 10s timeout and 3 retries, then applies opts in order.
func New(opts ...Option) (*Client, error) {
	panic("TODO: set the defaults first, then apply each option, stopping at the first error")
}
