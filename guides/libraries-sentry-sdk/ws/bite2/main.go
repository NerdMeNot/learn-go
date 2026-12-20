package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/getsentry/sentry-go"
	sentryhttp "github.com/getsentry/sentry-go/http"
)

func main() {
	// No DSN: the SDK still recovers the panic, it just has nowhere to send it.
	if err := sentry.Init(sentry.ClientOptions{}); err != nil {
		log.Fatal(err)
	}

	for _, repanic := range []bool{false, true} {
		boom := func(w http.ResponseWriter, r *http.Request) {
			panic("something broke")
		}
		srv := httptest.NewUnstartedServer(sentryhttp.New(sentryhttp.Options{Repanic: repanic}).HandleFunc(boom))
		srv.Config.ErrorLog = log.New(io.Discard, "", 0) // net/http logs a stack trace for a panic it recovers
		srv.Start()

		resp, err := http.Get(srv.URL)
		if err != nil {
			fmt.Printf("Repanic: %-5v  the client got an error: %v\n", repanic, err)
		} else {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			fmt.Printf("Repanic: %-5v  the client got status %d, body %q\n", repanic, resp.StatusCode, body)
		}
		srv.Close()
	}
}
