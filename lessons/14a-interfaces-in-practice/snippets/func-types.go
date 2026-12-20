package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
)

// WriterFunc is a function type with a method, so a plain function can be
// used wherever an io.Writer is wanted.
type WriterFunc func(p []byte) (int, error)

func (f WriterFunc) Write(p []byte) (int, error) { return f(p) }

func main() {
	shout := WriterFunc(func(p []byte) (int, error) {
		return os.Stdout.Write(bytes.ToUpper(p))
	})
	fmt.Fprintln(shout, "written through a function")

	// http.HandlerFunc is the same trick for http.Handler, whose one method
	// is ServeHTTP.
	var h http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "hello from %s", r.URL.Path)
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/hi", nil))
	fmt.Println("the handler wrote:", rec.Body.String())
}
