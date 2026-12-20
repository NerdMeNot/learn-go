package users

import (
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	cases := []struct {
		name, method, path string
		status             int
		body               string
	}{
		{"found", "GET", "/users/1", 200, `{"id":1,"name":"Ada"}` + "\n"},
		{"missing", "GET", "/users/9", 404, "404 page not found\n"},
		{"not a number", "GET", "/users/abc", 400, "bad id\n"},
		{"wrong method", "DELETE", "/users/1", 405, "Method Not Allowed\n"},
	}
	h := Routes()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(c.method, c.path, nil))
			res := rec.Result()
			if res.StatusCode != c.status {
				t.Errorf("status = %d, want %d", res.StatusCode, c.status)
			}
			if got := rec.Body.String(); got != c.body {
				t.Errorf("body = %q, want %q", got, c.body)
			}
			t.Logf("%s %s: %d, Content-Type %q, Allow %q", c.method, c.path,
				res.StatusCode, res.Header.Get("Content-Type"), res.Header.Get("Allow"))
		})
	}
}
