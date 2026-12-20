// sony/gobreaker v2: a circuit breaker around any function. It counts the
// errors the function returns; which HTTP answers are errors is up to you.
package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/sony/gobreaker/v2"
)

var up = newUpstream()

var client = &http.Client{Timeout: 5 * time.Second}

type statusError struct{ code int }

func (e statusError) Error() string { return fmt.Sprintf("status %d", e.code) }

func get(url string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, statusError{resp.StatusCode} // 4xx and 5xx alike
	}
	return body, err
}

func newBreaker(name string, isSuccessful func(error) bool) *gobreaker.CircuitBreaker[[]byte] {
	return gobreaker.NewCircuitBreaker[[]byte](gobreaker.Settings{
		Name:    name,
		Timeout: 200 * time.Millisecond, // how long it stays open
		ReadyToTrip: func(c gobreaker.Counts) bool {
			return c.ConsecutiveFailures >= 3
		},
		OnStateChange: func(name string, from, to gobreaker.State) {
			fmt.Printf("    breaker %s: %s -> %s\n", name, from, to)
		},
		IsSuccessful: isSuccessful,
	})
}

func call(cb *gobreaker.CircuitBreaker[[]byte], path string) {
	body, err := cb.Execute(func() ([]byte, error) { return get(up.URL + path) })
	if err != nil {
		fmt.Printf("   %s: error: %v\n", path, err)
		return
	}
	fmt.Printf("   %s: %q\n", path, body)
}

func main() {
	defer up.Close()

	fmt.Println("1. Three 503s open the breaker; the fourth call never reaches the server:")
	cb := newBreaker("api", nil)
	for range 4 {
		call(cb, "/flaky?fail=9")
	}
	fmt.Println("2. After Timeout, one trial call is let through:")
	time.Sleep(250 * time.Millisecond)
	call(cb, "/flaky?fail=0")

	fmt.Println("3. Three 404s, the default IsSuccessful:")
	for range 3 {
		call(cb, "/missing")
	}
	fmt.Println("4. Three 404s, with 4xx counted as success:")
	cb = newBreaker("api2", func(err error) bool {
		var se statusError
		return err == nil || errors.As(err, &se) && se.code < 500
	})
	for range 3 {
		call(cb, "/missing")
	}
	fmt.Println("   state:", cb.State())
}
