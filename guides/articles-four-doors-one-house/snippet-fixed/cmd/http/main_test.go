package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newShop is a real, empty shop with one $40 order in it.
func newShop(t *testing.T) http.Handler {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	schema, err := os.ReadFile("../../schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatal(err)
	}
	return routes(db)
}

func refund(shop http.Handler, amount string) int {
	form := url.Values{"amount": {amount}}.Encode()
	req := httptest.NewRequest("POST", "/orders/1/refund", strings.NewReader(form))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res := httptest.NewRecorder()
	shop.ServeHTTP(res, req)
	return res.Code
}

func TestCanRefundWhatTheyPaid(t *testing.T) {
	if code := refund(newShop(t), "40"); code != http.StatusOK {
		t.Fatalf("got %d, want 200", code)
	}
}

func TestCantRefundMoreThanTheyPaid(t *testing.T) {
	if code := refund(newShop(t), "400"); code != http.StatusUnprocessableEntity {
		t.Fatalf("got %d, want 422", code)
	}
}

func TestCantRefundItTwice(t *testing.T) {
	shop := newShop(t)
	refund(shop, "40")
	if code := refund(shop, "40"); code != http.StatusUnprocessableEntity {
		t.Fatalf("got %d, want 422", code)
	}
}
