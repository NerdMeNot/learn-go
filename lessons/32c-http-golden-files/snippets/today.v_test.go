package weather

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestToday(t *testing.T) {
	req := httptest.NewRequest("GET", "/today?city=Lima", nil)
	rec := httptest.NewRecorder()
	Today(rec, req)

	res := rec.Result()
	if res.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", res.StatusCode)
	}
	t.Log("status:", res.StatusCode)
	t.Log("type:  ", res.Header.Get("Content-Type"))
	t.Log("body:  ", rec.Body.String())
}
