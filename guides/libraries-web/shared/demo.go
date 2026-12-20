package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"
)

// demo sends the same nine requests to the API at base and prints, for each, the
// status, the Content-Type and the body (only its size if it is HTML), plus the
// Allow and Location headers when the server sent them.
func demo(base string) {
	reqs := []struct{ method, path, body string }{
		{"GET", "/books/1", ""},
		{"GET", "/books/9", ""},
		{"GET", "/books/abc", ""},
		{"POST", "/books", `{"title":"Concurrency in Go"}`},
		{"POST", "/books", `{"title":""}`},
		{"POST", "/books", `{"title":`},
		{"DELETE", "/books/1", ""},
		{"GET", "/books/1/", ""},
		{"GET", "/authors", ""},
	}
	// Show redirects instead of following them.
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for _, r := range reqs {
		req, err := http.NewRequest(r.method, base+r.path, strings.NewReader(r.body))
		if err != nil {
			panic(err)
		}
		if r.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := client.Do(req)
		if err != nil {
			panic(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		text := strings.TrimSpace(string(body))
		if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
			text = fmt.Sprintf("(%d bytes of HTML)", len(body))
		}
		extra := ""
		for _, h := range []string{"Allow", "Location"} {
			if v := resp.Header.Get(h); v != "" {
				extra += "  " + h + ": " + v
			}
		}
		fmt.Fprintf(w, "%s %s\t%d\t%s\t%s%s\n", r.method, r.path, resp.StatusCode,
			resp.Header.Get("Content-Type"), text, extra)
	}
	w.Flush()
}
