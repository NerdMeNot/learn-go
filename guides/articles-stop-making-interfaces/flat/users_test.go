package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func newApp(t *testing.T) http.Handler {
	users, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	return routes(users)
}

func send(app http.Handler, method, path, body string) *httptest.ResponseRecorder {
	res := httptest.NewRecorder()
	app.ServeHTTP(res, httptest.NewRequest(method, path, strings.NewReader(body)))
	return res
}

func TestPhoneIsSaved(t *testing.T) {
	app := newApp(t)
	send(app, "POST", "/users", `{"email":"ada@example.com","phone":"555-0142"}`)

	res := send(app, "GET", "/users/1", "")
	if !strings.Contains(res.Body.String(), `"phone":"555-0142"`) {
		t.Fatalf("no phone number in %s", res.Body)
	}
}

func TestEmailTaken(t *testing.T) {
	app := newApp(t)
	send(app, "POST", "/users", `{"email":"ada@example.com"}`)

	res := send(app, "POST", "/users", `{"email":"ada@example.com"}`)
	if res.Code != http.StatusConflict {
		t.Fatalf("got %d, want 409", res.Code)
	}
}

func TestEmailIsRequired(t *testing.T) {
	res := send(newApp(t), "POST", "/users", `{"phone":"555-0142"}`)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", res.Code)
	}
}
