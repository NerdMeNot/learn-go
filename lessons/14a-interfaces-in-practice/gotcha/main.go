package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

// statusRecorder wraps a ResponseWriter to remember the status code.
// Embedding the interface brings Header, Write and WriteHeader along.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// logStatus is middleware: it hands the handler a wrapped writer.
func logStatus(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, req)
		fmt.Println("status:", rec.status)
	})
}

// events streams: it sends each event to the client right away.
func events(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintln(w, "event: 1")
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

func main() {
	w := httptest.NewRecorder() // a ResponseWriter that is also a Flusher
	logStatus(http.HandlerFunc(events)).ServeHTTP(w, httptest.NewRequest("GET", "/events", nil))
	fmt.Println("flushed:", w.Flushed)
}
