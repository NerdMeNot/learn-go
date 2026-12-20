package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// serve starts a service that answers every request with code and body.
func serve(t *testing.T, code int, body string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(code)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestCheckUp(t *testing.T) {
	url := serve(t, 200, `{"status": "ok"}`)
	got := New().Check(context.Background(), url)
	if !got.Up || got.Status != "ok" || got.Err != nil {
		t.Fatalf("got %+v, want an up service", got)
	}
}

func TestCheckDown(t *testing.T) {
	url := serve(t, 503, `{"status": "down"}`)
	got := New().Check(context.Background(), url)
	if got.Up || got.Status != "down" {
		t.Fatalf("got %+v, want a down service", got)
	}
}

// urlFile is written by TestWriteURLFile and read by TestLoadURLs.
var urlFile string

func TestWriteURLFile(t *testing.T) {
	dir, err := os.MkdirTemp("", "pulse")
	if err != nil {
		t.Fatal(err)
	}
	urlFile = filepath.Join(dir, "urls.txt")
	if err := os.WriteFile(urlFile, []byte("# comment\nhttp://a\n\nhttp://b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadURLs(t *testing.T) {
	got, err := LoadURLs(urlFile)
	if err != nil || len(got) != 2 {
		t.Fatalf("got %v, %v; want 2 urls", got, err)
	}
}
