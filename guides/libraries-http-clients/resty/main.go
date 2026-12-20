// go-resty/resty v2: a chainable client with JSON helpers and retries. Retries
// are off until SetRetryCount, and then happen only on errors unless a retry
// condition says otherwise.
package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
)

var up = newUpstream()

func main() {
	defer up.Close()

	client := resty.New().
		SetBaseURL(up.URL).
		SetTimeout(5 * time.Second).
		SetRetryCount(3). // retries, so 4 attempts in all
		SetRetryWaitTime(10 * time.Millisecond).
		SetRetryMaxWaitTime(100 * time.Millisecond).
		SetLogger(quiet{}) // the default logs a WARN line for every retried error

	fmt.Println("1. GET, two 503s then 200, with only SetRetryCount:")
	show(client.R().Get("/flaky?fail=2"))
	fmt.Println("2. A closed connection is an error, so it is retried:")
	show(client.R().Get("/reset"))

	client.AddRetryCondition(func(r *resty.Response, err error) bool {
		return err != nil || r.StatusCode() == 429 || r.StatusCode() >= 500
	})
	client.AddRetryHook(func(r *resty.Response, err error) {
		fmt.Printf("    client: attempt %d failed, retrying\n", r.Request.Attempt)
	})
	fmt.Println("3. The same GET with a retry condition for 429 and 5xx:")
	show(client.R().Get("/flaky?fail=2&k=2"))
	fmt.Println("4. 429 with Retry-After: 1:")
	start := time.Now()
	show(client.R().Get("/busy"))
	fmt.Println("   waited at least 1s:", time.Since(start) >= time.Second)
	client.SetRetryAfter(func(_ *resty.Client, r *resty.Response) (time.Duration, error) {
		if s, err := strconv.Atoi(r.Header().Get("Retry-After")); err == nil {
			return time.Duration(s) * time.Second, nil
		}
		return 0, nil // 0, nil: use the backoff
	})
	fmt.Println("5. 429 with Retry-After: 1, after SetRetryAfter:")
	start = time.Now()
	show(client.R().Get("/busy?k=2"))
	fmt.Println("   waited at least 1s:", time.Since(start) >= time.Second)
	client.SetRetryMaxWaitTime(2 * time.Second)
	fmt.Println("   again, after SetRetryMaxWaitTime(2 * time.Second):")
	start = time.Now()
	show(client.R().Get("/busy?k=3"))
	fmt.Println("   waited at least 1s:", time.Since(start) >= time.Second)
	fmt.Println("6. POST, the body is sent again:")
	show(client.R().SetBody("hello").Post("/echo?fail=1"))
	fmt.Println("7. Always 503:")
	show(client.R().Get("/flaky?fail=9"))
}

func show(resp *resty.Response, err error) {
	if err != nil {
		fmt.Println("   error:", up.hide(err.Error()))
		return
	}
	fmt.Printf("   err == nil, %s %q, IsError() %v\n", resp.Status(), strings.TrimSpace(resp.String()), resp.IsError())
}

type quiet struct{}

func (quiet) Errorf(string, ...any) {}
func (quiet) Warnf(string, ...any)  {}
func (quiet) Debugf(string, ...any) {}
