package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthGet(t *testing.T) {
	rec := httptest.NewRecorder()
	Health(rec, httptest.NewRequest("GET", "/healthz", nil))
	res := rec.Result() // the response as sent: headers set after writing are not in it
	if res.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", res.StatusCode)
	}
	if ct := res.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var body map[string]string
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("body is not JSON: %v", err)
	}
	if body["status"] != "ok" || len(body) != 1 {
		t.Errorf("body = %v, want {status: ok}", body)
	}
}

func TestHealthOtherMethods(t *testing.T) {
	for _, m := range []string{"POST", "DELETE", "PUT"} {
		t.Run(m, func(t *testing.T) {
			rec := httptest.NewRecorder()
			Health(rec, httptest.NewRequest(m, "/healthz", nil))
			res := rec.Result()
			if res.StatusCode != http.StatusMethodNotAllowed {
				t.Errorf("status = %d, want 405", res.StatusCode)
			}
			if a := res.Header.Get("Allow"); a != "GET" {
				t.Errorf("Allow = %q, want GET", a)
			}
		})
	}
}
