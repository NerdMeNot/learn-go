// things is not part of gohelp and not part of Anthropic's API. It POSTs to a toy endpoint of the
// stand-in that creates a "thing", and tries again when no answer comes back.
package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

var key = flag.String("key", "", "send this as an Idempotency-Key header")

func main() {
	flag.Parse()
	for n := 1; n <= 3; n++ {
		req, _ := http.NewRequest("POST", os.Getenv("ANTHROPIC_BASE_URL")+"/v1/things", strings.NewReader(`{"name":"report"}`))
		if *key != "" {
			req.Header.Set("Idempotency-Key", *key)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Printf("attempt %d: no answer (%v)\n", n, err)
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Printf("attempt %d: %s", n, body)
		return
	}
}
