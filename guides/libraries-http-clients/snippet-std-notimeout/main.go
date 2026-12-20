// http.Get uses http.DefaultClient, which has no timeout: it waits as long as
// the server takes. This server answers after 2s; one that never answers would
// keep the caller (and its goroutine) waiting for ever.
package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func main() {
	up := newUpstream()
	defer up.Close()

	fmt.Println("http.DefaultClient.Timeout =", http.DefaultClient.Timeout)
	start := time.Now()
	resp, err := http.Get(up.URL + "/slow")
	if err != nil {
		panic(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("%s %q after %s\n", resp.Status, body, time.Since(start).Round(time.Second))
}
