package weather

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTemp(t *testing.T) {
	// A real HTTP server on a local port, with a handler written for this test.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("city"); got != "São Paulo" {
			t.Errorf("server got city=%q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"temp_c": 23.5}`))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	got, err := c.Temp(t.Context(), "São Paulo")
	if err != nil || got != 23.5 {
		t.Fatalf("Temp = %v, %v; want 23.5", got, err)
	}
}

func TestTempServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream timeout", http.StatusBadGateway)
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	_, err := c.Temp(t.Context(), "Oslo")
	if err == nil {
		t.Fatal("Temp ignored a 502")
	}
	t.Log("Temp returned:", err)
}
