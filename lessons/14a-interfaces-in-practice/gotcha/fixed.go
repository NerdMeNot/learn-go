package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Unwrap gives http.ResponseController the writer underneath.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func logStatus(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, req)
		fmt.Println("status:", rec.status)
	})
}

// events asks a ResponseController to flush. It follows Unwrap down to a
// writer that can, and says so if none can.
func events(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintln(w, "event: 1")
	if err := http.NewResponseController(w).Flush(); err != nil {
		fmt.Println("flush:", err)
	}
}

func main() {
	w := httptest.NewRecorder()
	logStatus(http.HandlerFunc(events)).ServeHTTP(w, httptest.NewRequest("GET", "/events", nil))
	fmt.Println("flushed:", w.Flushed)
}
