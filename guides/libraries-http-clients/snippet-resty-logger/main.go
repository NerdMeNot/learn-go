// resty.New() with retries on and the default logger: each retried error is a
// WARN line on stderr, and the final one an ERROR line.
package main

import (
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
)

func main() {
	up := newUpstream()
	defer up.Close()

	client := resty.New().SetRetryCount(1).SetRetryWaitTime(10 * time.Millisecond)
	_, err := client.R().Get(up.URL + "/reset")
	fmt.Println("error:", up.hide(err.Error()))
}
