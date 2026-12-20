package client

import (
	"errors"
	"fmt"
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
	return func(c *Client) error {
		if d <= 0 {
			return fmt.Errorf("timeout %v: must be positive", d)
		}
		c.timeout = d
		return nil
	}
}

// WithRetries sets the number of retries. 0 is allowed and means "never retry".
func WithRetries(n int) Option {
	return func(c *Client) error {
		if n < 0 {
			return errBadRetries
		}
		c.retries = n
		return nil
	}
}

// New makes a Client with a 10s timeout and 3 retries, then applies opts in order.
func New(opts ...Option) (*Client, error) {
	c := &Client{timeout: 10 * time.Second, retries: 3}
	for _, opt := range opts {
		if err := opt(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}
