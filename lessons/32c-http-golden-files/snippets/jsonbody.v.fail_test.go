package weather

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

// Compares the body as text.
func TestText(t *testing.T) {
	rec := httptest.NewRecorder()
	Today(rec, httptest.NewRequest("GET", "/today", nil))
	if got, want := rec.Body.String(), `{"city":"Lima","temp_c":19}`; got != want {
		t.Errorf("body = %q\nwant   %q", got, want)
	}
}

// Decodes the body, then compares the values.
func TestDecoded(t *testing.T) {
	rec := httptest.NewRecorder()
	Today(rec, httptest.NewRequest("GET", "/today", nil))
	var got Forecast
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("body is not JSON: %v", err)
	}
	if want := (Forecast{City: "Lima", TempC: 19}); got != want {
		t.Errorf("forecast = %+v, want %+v", got, want)
	}
}
