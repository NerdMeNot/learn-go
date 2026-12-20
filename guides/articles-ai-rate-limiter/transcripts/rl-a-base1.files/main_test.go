package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAddThenList(t *testing.T) {
	srv := newServer()

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest("POST", "/items", strings.NewReader(`{"Name":"pen"}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /items = %d, want 201", rec.Code)
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest("GET", "/items", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"pen"`) {
		t.Fatalf("GET /items = %d %q", rec.Code, rec.Body.String())
	}
}
