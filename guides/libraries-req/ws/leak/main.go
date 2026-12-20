// resp.Dump() is the debugging feature req is known for. Here is what it prints
// for a request that carries a bearer token, and a small function that hides it.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"

	"github.com/imroc/req/v3"
)

var authLine = regexp.MustCompile(`(?im)^(authorization:).*$`)

func redact(dump string) string {
	return authLine.ReplaceAllString(dump, "$1 [hidden]")
}

// tidy makes a dump easier to read here: Windows-style line endings become plain
// ones, and the test server's random port becomes PORT.
func tidy(dump, addr string) string {
	dump = strings.ReplaceAll(dump, "\r\n", "\n")
	return strings.ReplaceAll(dump, addr, "127.0.0.1:PORT")
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header()["Date"] = nil
		http.Error(w, "no such report", http.StatusNotFound)
	}))
	defer srv.Close()

	client := req.C().
		SetCommonBearerAuthToken("tok_live_51Hxyz-not-a-real-token").
		EnableDumpEachRequest()

	resp, err := client.R().Get(srv.URL + "/reports/7")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	if !resp.IsSuccessState() {
		dump := tidy(resp.Dump(), srv.Listener.Addr().String())
		fmt.Println("what we would log:")
		fmt.Println(dump)
		fmt.Println("what we should log:")
		fmt.Println(redact(dump))
	}
}
