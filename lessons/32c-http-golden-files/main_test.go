package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGreet(t *testing.T) {
	rec := httptest.NewRecorder()
	Greet(rec, httptest.NewRequest("GET", "/greet?name=Ada", nil))

	res := rec.Result()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.StatusCode)
	}
	if ct := res.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var body struct{ Greeting string }
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Greeting != "hello, Ada" {
		t.Errorf("greeting = %q, want %q", body.Greeting, "hello, Ada")
	}
}

func TestGreetNoName(t *testing.T) {
	rec := httptest.NewRecorder()
	Greet(rec, httptest.NewRequest("GET", "/greet", nil))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}
