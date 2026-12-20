package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/a-h/templ"
)

func price(item string) (string, error) {
	if item == "coffee" {
		return "", errors.New("price service is down")
	}
	return "2.50", nil
}

func main() {
	var buf bytes.Buffer
	err := page().Render(context.Background(), &buf)
	fmt.Printf("Render into a buffer: %q\n  error: %v\n\n", buf.String(), err)

	rec := httptest.NewRecorder()
	err = page().Render(context.Background(), rec)
	fmt.Printf("Render straight into the response: status %d, body %q\n  error: %v\n\n", rec.Code, rec.Body.String(), err)

	rec = httptest.NewRecorder()
	templ.Handler(page()).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	fmt.Printf("templ.Handler: status %d, body %q\n\n", rec.Code, rec.Body.String())

	rec = httptest.NewRecorder()
	templ.Handler(page(), templ.WithStreaming()).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	fmt.Printf("templ.Handler with streaming: status %d, body %q\n", rec.Code, rec.Body.String())
}
