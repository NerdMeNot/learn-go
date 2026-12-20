package weather

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// roundTripFunc makes a plain function an http.RoundTripper, the interface behind every
// http.Client: one method, RoundTrip(*Request) (*Response, error).
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTempRoundTripper(t *testing.T) {
	var seen []string // the fake is a spy too: it records each request
	fake := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		seen = append(seen, r.Method+" "+r.URL.String())
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"temp_c": 31}`)),
		}, nil
	})
	c := &Client{BaseURL: "https://api.weather.example", HTTP: &http.Client{Transport: fake}}

	got, err := c.Temp(t.Context(), "Lagos")
	if err != nil || got != 31 {
		t.Fatalf("Temp = %v, %v; want 31", got, err)
	}
	t.Logf("requests: %q", seen)
}

func TestTempNetworkDown(t *testing.T) {
	down := errors.New("no route to host")
	fake := roundTripFunc(func(*http.Request) (*http.Response, error) { return nil, down })
	c := &Client{BaseURL: "https://api.weather.example", HTTP: &http.Client{Transport: fake}}

	_, err := c.Temp(t.Context(), "Lagos")
	if !errors.Is(err, down) {
		t.Fatalf("Temp = %v, want it to wrap %v", err, down)
	}
	t.Log("Temp returned:", err)
}
