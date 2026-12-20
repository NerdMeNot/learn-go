package main

import (
	"log"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"signup/handler"
	"signup/repository"
	"signup/service"
	"strings"
	"testing"
)

// newApp wires the app up exactly like main does, with a database of its own.
func newApp(t *testing.T) http.Handler {
	log.SetFlags(0)
	repo, err := repository.NewSQLite(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	return handler.New(service.New(repo))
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
