package weather

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGet(t *testing.T) {
	// New in Go 1.27: an in-memory server, closed when the test ends.
	srv := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"city":"Lima","temp_c":19}`))
	}))
	client := srv.Client()
	t.Logf("srv.URL = %q, srv.Listener = %v", srv.URL, srv.Listener)

	got, err := Get(client, srv.URL, "Lima")
	if err != nil || got.TempC != 19 {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	// The in-memory network answers any host name.
	got, err = Get(client, "http://api.weather.example", "Lima")
	if err != nil || got.City != "Lima" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	t.Logf("both requests reached the test server")
}
