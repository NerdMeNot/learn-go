package fetch

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// spyBody is a response body that records whether it was closed.
type spyBody struct {
	io.Reader
	closed bool
}

func (b *spyBody) Close() error { b.closed = true; return nil }

// script is a fake RoundTripper: it answers with the next status in its list (0 means a
// network error) and keeps every body it handed out, so the test can check they were closed.
type script struct {
	statuses []int
	calls    int
	bodies   []*spyBody
}

func (s *script) RoundTrip(r *http.Request) (*http.Response, error) {
	status := s.statuses[s.calls]
	s.calls++
	if status == 0 {
		return nil, errors.New("connection reset by peer")
	}
	b := &spyBody{Reader: strings.NewReader("body " + http.StatusText(status))}
	s.bodies = append(s.bodies, b)
	return &http.Response{StatusCode: status, Status: http.StatusText(status), Body: b, Request: r}, nil
}

func TestGetWithRetry(t *testing.T) {
	cases := []struct {
		name      string
		statuses  []int
		attempts  int
		wantBody  string // "" means an error is expected
		wantCalls int
	}{
		{"first try", []int{200}, 3, "body OK", 1},
		{"after a 503", []int{503, 200}, 3, "body OK", 2},
		{"after a network error", []int{0, 200}, 3, "body OK", 2},
		{"404 is not retried", []int{404, 200}, 3, "", 1},
		{"gives up", []int{500, 502, 503}, 3, "", 3},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &script{statuses: c.statuses}
			body, err := GetWithRetry(&http.Client{Transport: fake}, "https://api.example/x", c.attempts)
			if c.wantBody == "" && err == nil {
				t.Errorf("got body %q and no error, want an error", body)
			}
			if c.wantBody != "" && (err != nil || string(body) != c.wantBody) {
				t.Errorf("got %q, %v; want %q", body, err, c.wantBody)
			}
			if fake.calls != c.wantCalls {
				t.Errorf("made %d requests, want %d", fake.calls, c.wantCalls)
			}
			for i, b := range fake.bodies {
				if !b.closed {
					t.Errorf("body of response %d was not closed", i+1)
				}
			}
		})
	}
}
