// hashicorp/go-retryablehttp: a client that retries connection errors and 5xx
// answers (except 501) with exponential backoff, and rewinds request bodies.
package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/hashicorp/go-retryablehttp"
)

var up = newUpstream()

func main() {
	defer up.Close()

	client := retryablehttp.NewClient()
	client.Logger = nil // the default logs every request to stderr
	client.RetryMax = 3 // retries, so 4 attempts in all
	client.RetryWaitMin = 10 * time.Millisecond
	client.RetryWaitMax = 100 * time.Millisecond
	client.HTTPClient.Timeout = 5 * time.Second
	client.RequestLogHook = func(_ retryablehttp.Logger, r *http.Request, retry int) {
		if retry > 0 {
			fmt.Printf("    client: retry %d\n", retry)
		}
	}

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
	fmt.Println("5. A closed connection is retried:")
	show(client.Get(up.URL + "/reset"))
	fmt.Println("6. Always 503:")
	show(client.Get(up.URL + "/flaky?fail=9"))

	fmt.Println("7. As a *http.Client, with the last answer passed through:")
	client.ErrorHandler = retryablehttp.PassthroughErrorHandler
	std := client.StandardClient()
	show(std.Get(up.URL + "/flaky?fail=9&k=2"))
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
