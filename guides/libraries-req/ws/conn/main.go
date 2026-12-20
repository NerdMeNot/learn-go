// A retry condition that only looks at the status code, against a server that
// hangs up on the first request without answering. Run it with the argument
// "fixed" to see the same condition with the connection error handled.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"

	"github.com/imroc/req/v3"
)

func main() {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			conn, _, _ := w.(http.Hijacker).Hijack()
			conn.Close() // no answer at all
			return
		}
		fmt.Fprint(w, "ok")
	}))
	defer srv.Close()

	fixed := len(os.Args) > 1 && os.Args[1] == "fixed"
	client := req.C().
		SetCommonRetryCount(3).
		SetCommonRetryFixedInterval(0).
		AddCommonRetryCondition(func(resp *req.Response, err error) bool {
			if fixed && err != nil {
				return true
			}
			return resp.StatusCode >= 500
		})

	resp, err := client.R().Get(srv.URL)
	fmt.Println("error:", err)
	fmt.Println("answer:", resp.Status)
	fmt.Println("requests the server saw:", hits.Load())
}
