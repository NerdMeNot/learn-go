package weather

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGet(t *testing.T) {
	// A pretend weather service, written right here in the test.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Log("server got:", r.URL.RequestURI())
		fmt.Fprint(w, `{"city":"São Paulo","temp_c":24}`)
	}))
	defer srv.Close()

	got, err := Get(srv.Client(), srv.URL, "São Paulo")
	if err != nil || got.TempC != 24 {
		t.Errorf("Get = %+v, %v", got, err)
	}
}

func TestGetServiceDown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "try later", http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	_, err := Get(srv.Client(), srv.URL, "Lima")
	if err == nil {
		t.Fatal("want an error for a 503")
	}
	t.Log("error:", err)
}
