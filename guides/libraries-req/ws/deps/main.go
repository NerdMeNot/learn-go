// Importing req and making one call, so `go list -deps` can show what comes with it.
package main

import (
	"fmt"

	"github.com/imroc/req/v3"
)

func main() {
	resp, err := req.C().R().Get("https://example.com")
	fmt.Println(resp != nil, err)
}
