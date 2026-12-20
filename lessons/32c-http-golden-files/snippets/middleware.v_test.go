package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireToken(t *testing.T) {
	cases := []struct {
		name, header string
		status       int
		reached      bool
	}{
		{"no header", "", 401, false},
		{"wrong token", "Bearer nope", 401, false},
		{"right token", "Bearer s3cret", 200, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// A stand-in for the real handler, which records whether it ran.
			reached := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reached = true
			})
			req := httptest.NewRequest("GET", "/admin", nil)
			if c.header != "" {
				req.Header.Set("Authorization", c.header)
			}
			rec := httptest.NewRecorder()
			RequireToken("s3cret", next).ServeHTTP(rec, req)

			if rec.Code != c.status || reached != c.reached {
				t.Errorf("status %d, reached %v; want %d, %v", rec.Code, reached, c.status, c.reached)
			}
			t.Logf("status %d, next reached: %v, WWW-Authenticate: %q", rec.Code, reached,
				rec.Result().Header.Get("WWW-Authenticate"))
		})
	}
}
