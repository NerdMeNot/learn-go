package greet

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGreet(t *testing.T) {
	srv := httptest.NewServer(NewMux())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/greet/Zoë")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type %q, want application/json", ct)
	}
	var got map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("the body is not JSON: %v", err)
	}
	if got["greeting"] != "hello, Zoë" {
		t.Errorf("greeting %q, want %q", got["greeting"], "hello, Zoë")
	}
}

func TestGreetStatuses(t *testing.T) {
	srv := httptest.NewServer(NewMux())
	defer srv.Close()

	cases := []struct {
		method, path string
		want         int
	}{
		{"POST", "/greet/ana", http.StatusMethodNotAllowed},
		{"GET", "/greet/", http.StatusNotFound},
		{"GET", "/greet/ana/extra", http.StatusNotFound},
	}
	for _, c := range cases {
		req, _ := http.NewRequest(c.method, srv.URL+c.path, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != c.want {
			t.Errorf("%s %s: status %d, want %d", c.method, c.path, resp.StatusCode, c.want)
		}
	}
}
