package fetch

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

func TestGetGivesUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// Go 1.27: a test server on an in-memory network, which the bubble can see into.
		srv := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-time.After(10 * time.Second): // far slower than Get's two seconds
			case <-r.Context().Done(): // the client gave up
			}
		}))
		start := time.Now()
		_, err := Get(t.Context(), srv.Client(), "http://example.com/")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("err = %v, want context.DeadlineExceeded", err)
		}
		t.Logf("gave up after %v of fake time", time.Since(start))
	})
}
