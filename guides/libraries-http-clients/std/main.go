// An HTTP client with only the standard library: timeouts at three levels,
// and a retry loop with backoff, jitter and Retry-After written by hand.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var up = newUpstream()

func main() {
	defer up.Close()

	fmt.Println("1. Client.Timeout covers the whole exchange:")
	client := &http.Client{Timeout: 300 * time.Millisecond}
	_, err := client.Get(up.URL + "/slow")
	fmt.Println("  ", up.hide(err.Error()))

	fmt.Println("2. A context deadline covers one request:")
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	req, _ := http.NewRequestWithContext(ctx, "GET", up.URL+"/slow", nil)
	_, err = http.DefaultClient.Do(req)
	cancel()
	fmt.Println("  ", up.hide(err.Error()))

	fmt.Println("3. Transport.ResponseHeaderTimeout waits only for the headers:")
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.ResponseHeaderTimeout = 300 * time.Millisecond
	_, err = (&http.Client{Transport: tr}).Get(up.URL + "/slow")
	fmt.Println("  ", up.hide(err.Error()))

	fmt.Println("4. A connection closed without an answer:")
	_, err = client.Get(up.URL + "/reset")
	fmt.Println("  ", up.hide(err.Error()))

	retrying := &http.Client{Timeout: 5 * time.Second}
	fmt.Println("5. GET, two 503s then 200:")
	show(do(retrying, newRequest("GET", "/flaky?fail=2", "")))
	fmt.Println("6. GET, 503 with Retry-After: 1:")
	start := time.Now()
	show(do(retrying, newRequest("GET", "/flaky?fail=1&after=1", "")))
	fmt.Println("   waited at least 1s:", time.Since(start) >= time.Second)
	fmt.Println("7. GET, 404 is not retried:")
	show(do(retrying, newRequest("GET", "/missing", "")))
	fmt.Println("8. POST, not retried without an Idempotency-Key:")
	show(do(retrying, newRequest("POST", "/echo?fail=1", "hello")))
	fmt.Println("9. POST with an Idempotency-Key, body sent again:")
	req = newRequest("POST", "/echo?fail=1&k=1", "hello")
	req.Header.Set("Idempotency-Key", "order-42")
	show(do(retrying, req))
	fmt.Println("10. GET, always 503: gives up after 4 attempts:")
	show(do(retrying, newRequest("GET", "/flaky?fail=9", "")))
}

func newRequest(method, path, body string) *http.Request {
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body) // NewRequest sets GetBody for a *strings.Reader
	}
	req, err := http.NewRequest(method, up.URL+path, r)
	if err != nil {
		panic(err)
	}
	return req
}

// do sends req and retries connection errors, 429, 502, 503 and 504, up to four
// attempts in all. It waits with exponential backoff and full jitter, or as long
// as Retry-After says. Methods that are not idempotent are retried only when the
// request carries an Idempotency-Key header. A body is sent again via GetBody.
func do(c *http.Client, req *http.Request) (*http.Response, error) {
	const attempts = 4
	const base, max = 50 * time.Millisecond, time.Second
	canRetry := req.Method == "GET" || req.Method == "HEAD" || req.Method == "PUT" ||
		req.Method == "DELETE" || req.Header.Get("Idempotency-Key") != ""

	for attempt := 1; ; attempt++ {
		if attempt > 1 && req.Body != nil {
			if req.GetBody == nil {
				return nil, errors.New("cannot retry: the body cannot be sent again")
			}
			body, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			req.Body = body
		}
		resp, err := c.Do(req)

		wait := min(max, base<<(attempt-1))
		wait = rand.N(wait + 1) // full jitter: anywhere from 0 to the backoff
		switch {
		case err != nil:
			if req.Context().Err() != nil {
				return nil, err // the caller gave up; do not retry
			}
		case resp.StatusCode == 429 || resp.StatusCode == 502 ||
			resp.StatusCode == 503 || resp.StatusCode == 504:
			if s, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil {
				wait = time.Duration(s) * time.Second
			}
		default:
			return resp, nil // success, or an answer that retrying will not change
		}
		if !canRetry || attempt == attempts {
			return resp, err
		}
		if resp != nil {
			io.Copy(io.Discard, resp.Body) // drain, so the connection is reused
			resp.Body.Close()
		}
		fmt.Printf("    client: attempt %d failed, retrying\n", attempt)
		select {
		case <-time.After(wait):
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
	}
}

func show(resp *http.Response, err error) {
	if err != nil {
		fmt.Println("   error:", up.hide(err.Error()))
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("   %s %q\n", resp.Status, strings.TrimSpace(string(body)))
}
