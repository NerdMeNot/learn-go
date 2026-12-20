// retryablehttp.NewClient() with nothing changed: its Logger writes a line to
// stderr for every request and every retry.
package main

import (
	"fmt"

	"github.com/hashicorp/go-retryablehttp"
)

func main() {
	up := newUpstream()
	defer up.Close()

	resp, err := retryablehttp.Get(up.URL + "/flaky?fail=1")
	if err != nil {
		panic(err)
	}
	resp.Body.Close()
	fmt.Println(resp.Status)
}
