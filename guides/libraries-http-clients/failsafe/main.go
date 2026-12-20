// failsafe-go: resilience policies (retry, circuit breaker, timeout) composed
// around an http.RoundTripper, so the result is an ordinary *http.Client.
package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/failsafe-go/failsafe-go"
	"github.com/failsafe-go/failsafe-go/circuitbreaker"
	"github.com/failsafe-go/failsafe-go/failsafehttp"
	"github.com/failsafe-go/failsafe-go/retrypolicy"
	"github.com/failsafe-go/failsafe-go/timeout"
)

var up = newUpstream()

func main() {
	defer up.Close()

	// Retries connection errors, 429 and 5xx except 501, waiting as Retry-After says.
	retry := failsafehttp.NewRetryPolicyBuilder().
		WithBackoff(10*time.Millisecond, 100*time.Millisecond).
		WithMaxRetries(3).
		OnRetry(func(e failsafe.ExecutionEvent[*http.Response]) {
			fmt.Printf("    client: retry %d\n", e.Attempts()-1)
		}).
		Build()
	client := &http.Client{Transport: failsafehttp.NewRoundTripper(nil, retry)}

	fmt.Println("1. GET, two 503s then 200:")
	show(client.Get(up.URL + "/flaky?fail=2"))
	fmt.Println("2. 429 with Retry-After: 1:")
	start := time.Now()
	show(client.Get(up.URL + "/busy"))
	fmt.Println("   waited at least 1s:", time.Since(start) >= time.Second)
	fmt.Println("3. POST, the body is sent again:")
	show(client.Post(up.URL+"/echo?fail=1", "text/plain", strings.NewReader("hello")))
	fmt.Println("4. 404 is not retried:")
	show(client.Get(up.URL + "/missing"))
	fmt.Println("5. Always 503:")
	_, err := client.Get(up.URL + "/flaky?fail=9")
	msg := up.hide(err.Error())
	fmt.Println("   error:", msg[:strings.Index(msg, " map[")], "...")
	fmt.Println("   error is ExceededError:", retrypolicy.IsExceededError(err))

	fmt.Println("6. Always 503, with ReturnLastFailure:")
	last := &http.Client{Transport: failsafehttp.NewRoundTripper(nil,
		failsafehttp.NewRetryPolicyBuilder().WithMaxRetries(1).ReturnLastFailure().Build())}
	show(last.Get(up.URL + "/flaky?fail=9&k=1"))

	fmt.Println("7. A timeout policy of 300ms:")
	slow := &http.Client{Transport: failsafehttp.NewRoundTripper(nil,
		timeout.New[*http.Response](300*time.Millisecond))}
	show(slow.Get(up.URL + "/slow"))

	fmt.Println("8. A circuit breaker that opens after 3 failures in a row:")
	breaker := circuitbreaker.NewBuilder[*http.Response]().
		HandleIf(func(r *http.Response, err error) bool { return err != nil || r.StatusCode >= 500 }).
		WithFailureThreshold(3).
		WithDelay(200 * time.Millisecond). // how long it stays open
		OnStateChanged(func(e circuitbreaker.StateChangedEvent) {
			fmt.Printf("    breaker: %s -> %s\n", e.OldState, e.NewState)
		}).
		Build()
	guarded := &http.Client{Transport: failsafehttp.NewRoundTripper(nil, breaker)}
	for i := 1; i <= 4; i++ {
		show(guarded.Get(fmt.Sprintf("%s/flaky?fail=9&k=b%d", up.URL, i)))
	}
	time.Sleep(250 * time.Millisecond)
	show(guarded.Get(up.URL + "/flaky?fail=0"))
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
