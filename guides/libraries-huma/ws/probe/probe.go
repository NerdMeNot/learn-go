// Package probe sends one request to an http.Handler in-process (no port, no
// network) and prints what came back, so each program can show its requests.
package probe

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

// Do calls h with the request and prints the status, content type and body.
func Do(h http.Handler, method, path, body string) {
	var rd *bytes.Reader
	if body != "" {
		rd = bytes.NewReader([]byte(body))
	} else {
		rd = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, rd)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	fmt.Printf("%s %s %s\n", method, path, body)
	fmt.Printf("  -> %d %s\n", rec.Code, rec.Header().Get("Content-Type"))
	if out := strings.TrimSpace(rec.Body.String()); out != "" {
		fmt.Printf("  %s\n", out)
	}
	fmt.Println()
}
