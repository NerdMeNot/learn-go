// The v4 way of calling backoff.Retry, built against v7: the operation now
// returns a value and an error, and Retry takes a context and options.
package main

import (
	"fmt"
	"net/http"

	"github.com/cenkalti/backoff/v7"
)

func main() {
	op := func() error {
		resp, err := http.Get("http://localhost:8080/")
		if err != nil {
			return err
		}
		return resp.Body.Close()
	}
	err := backoff.Retry(op, backoff.NewExponentialBackOff())
	fmt.Println(err)
}
