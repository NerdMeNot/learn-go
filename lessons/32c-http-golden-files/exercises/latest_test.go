package release

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func server(t *testing.T, status int, body string) *httptest.Server {
	return httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/latest" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
}

func TestLatest(t *testing.T) {
	srv := server(t, 200, `{"version":"1.27.5"}`)
	got, err := Latest(t.Context(), srv.Client(), "http://releases.example")
	if err != nil || got != "1.27.5" {
		t.Errorf("Latest = %q, %v; want 1.27.5, nil", got, err)
	}
}

func TestLatestErrors(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
	}{
		{"server error", 500, "oops"},
		{"not found", 404, ""},
		{"not JSON", 200, "<html>"},
		{"no version", 200, `{"name":"go"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := server(t, c.status, c.body)
			if got, err := Latest(t.Context(), srv.Client(), "http://releases.example"); err == nil {
				t.Errorf("Latest = %q, nil; want an error", got)
			}
		})
	}
}
