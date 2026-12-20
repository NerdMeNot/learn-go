package trial

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

func TestGivesUpOnASlowMailService(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		mail := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			<-r.Context().Done() // never answers
		}))
		defer mail.Close()

		started := time.Now()

		err := SendReminder(t.Context(), mail.Client(), mail.URL)

		t.Logf("sat here for %v", time.Since(started))
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("want a timeout, got %v", err)
		}
	})
}
