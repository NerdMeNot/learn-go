package weather

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTemp(t *testing.T) {
	// New in Go 1.27: an in-memory network, no port, and a Cleanup that closes the server.
	srv := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Logf("server got %s %s from host %s", r.Method, r.URL, r.Host)
		w.Write([]byte(`{"temp_c": -4}`))
	}))

	// srv.Client() sends every request to the test server, whatever the address says.
	c := &Client{BaseURL: "https://api.weather.example", HTTP: srv.Client()}
	got, err := c.Temp(t.Context(), "Oslo")
	if err != nil || got != -4 {
		t.Fatalf("Temp = %v, %v; want -4", got, err)
	}
}
