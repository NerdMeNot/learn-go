// cenkalti/backoff v7: Retry calls an operation until it succeeds, returns a
// permanent error, or runs out of tries or time. It knows nothing about HTTP:
// the operation decides which answers are worth another try.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/cenkalti/backoff/v7"
)

var up = newUpstream()

var client = &http.Client{Timeout: 5 * time.Second}

// get returns the body of a 200, a RetryAfter error for 429 and 503, a plain
// (retryable) error for other 5xx and connection errors, and a permanent error
// for everything else.
func get(url string) backoff.Operation[string] {
	return func() (string, error) {
		resp, err := client.Get(url)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		switch {
		case resp.StatusCode == 200:
			return string(body), nil
		case resp.StatusCode == 429 || resp.StatusCode == 503:
			err := fmt.Errorf("status %s", resp.Status)
			if s, perr := strconv.Atoi(resp.Header.Get("Retry-After")); perr == nil {
				return "", backoff.RetryAfter(time.Duration(s)*time.Second, err)
			}
			return "", err
		case resp.StatusCode >= 500:
			return "", fmt.Errorf("status %s", resp.Status)
		default:
			return "", backoff.Permanent(fmt.Errorf("status %s", resp.Status))
		}
	}
}

func main() {
	defer up.Close()
	ctx := context.Background()

	b := backoff.NewExponentialBackOff()
	fmt.Printf("defaults: give up after %s, first wait %s (±%.0f%%), at most %s between tries\n",
		backoff.DefaultMaxElapsedTime, b.InitialInterval, b.RandomizationFactor*100, b.MaxInterval)
	b.InitialInterval = 10 * time.Millisecond
	b.MaxInterval = 100 * time.Millisecond
	opts := []backoff.RetryOption{
		backoff.WithBackOff(b),
		backoff.WithMaxTries(4),
		backoff.WithMaxElapsedTime(10 * time.Second),
		backoff.WithNotify(func(err error, _ time.Duration) {
			fmt.Println("    client: retrying after", up.hide(err.Error()))
		}),
	}

	fmt.Println("1. GET, two 503s then 200:")
	show(backoff.Retry(ctx, get(up.URL+"/flaky?fail=2"), opts...))
	fmt.Println("2. 429 with Retry-After: 1:")
	start := time.Now()
	show(backoff.Retry(ctx, get(up.URL+"/busy"), opts...))
	fmt.Println("   waited at least 1s:", time.Since(start) >= time.Second)
	fmt.Println("3. 404, a permanent error:")
	show(backoff.Retry(ctx, get(up.URL+"/missing"), opts...))
	fmt.Println("4. Always 503:")
	_, err := backoff.Retry(ctx, get(up.URL+"/flaky?fail=9"), opts...)
	fmt.Println("   error:", err)
	fmt.Println("   errors.Is(err, backoff.ErrExhausted):", errors.Is(err, backoff.ErrExhausted))
}

func show(body string, err error) {
	if err != nil {
		fmt.Println("   error:", up.hide(err.Error()))
		return
	}
	fmt.Printf("   %q\n", body)
}
