package weather

import (
	"net/http/httptest"
	"testing"
)

// Asks the handler's own header map.
func TestHeaderMap(t *testing.T) {
	rec := httptest.NewRecorder()
	Today(rec, httptest.NewRequest("GET", "/today", nil))
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
}

// Asks for the response as it was sent.
func TestResult(t *testing.T) {
	rec := httptest.NewRecorder()
	Today(rec, httptest.NewRequest("GET", "/today", nil))
	if got := rec.Result().Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
}
