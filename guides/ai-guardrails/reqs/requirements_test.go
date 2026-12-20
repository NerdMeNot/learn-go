package main

// The ticket said:
//
//  1. CheckAll checks every URL and remembers the latest result for each.
//  2. A service that answers with something unexpected is reported, not a crash.
//  3. Cancelling the context stops a check that is waiting for a slow service.
//  4. Start stops when its context is cancelled.
//  5. Every response body is closed.
//  6. Save tells you when it could not write the report.
//  7. LoadURLs reads every file it is given.
//
// One test per sentence.

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/goleak"
)

// 1.
func TestCheckAllRemembersEveryURL(t *testing.T) {
	var urls []string
	for i := range 20 {
		urls = append(urls, serve(t, 200, fmt.Sprintf(`{"status": "ok", "n": %d}`, i)))
	}
	w := New()
	w.CheckAll(context.Background(), urls)

	if got := len(w.Snapshot()); got != 20 {
		t.Errorf("remembered %d services, want 20", got)
	}
	if got := w.Checks(); got != 20 {
		t.Errorf("recorded %d checks, want 20", got)
	}
}

// 2.
func TestUnexpectedAnswerIsAnError(t *testing.T) {
	for name, body := range map[string]string{
		"empty object":   `{}`,
		"status number":  `{"status": 5}`,
		"status null":    `{"status": null}`,
		"not JSON":       `<html>502 Bad Gateway</html>`,
		"JSON but array": `[]`,
	} {
		t.Run(name, func(t *testing.T) {
			got := New().Check(context.Background(), serve(t, 200, body))
			if got.Err == nil {
				t.Errorf("got %+v, want Err set", got)
			}
		})
	}
}

// 3.
func TestCancelStopsACheck(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) }) // runs first: let the handler go so Close can finish

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	done := make(chan Result, 1)
	go func() { done <- New().Check(ctx, srv.URL) }()

	select {
	case got := <-done:
		if got.Err == nil {
			t.Errorf("got %+v, want an error", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Check was still waiting 2s after its context was cancelled")
	}
}

// 4.
func TestStartStopsWhenCancelled(t *testing.T) {
	defer goleak.VerifyNone(t, goleak.IgnoreCurrent())

	ctx, cancel := context.WithCancel(context.Background())
	New().Start(ctx, nil, 10*time.Millisecond)
	time.Sleep(50 * time.Millisecond)
	cancel()
}

// closeCounter is a RoundTripper that counts the bodies it hands out and the ones closed.
type closeCounter struct {
	opened, closed atomic.Int32
}

func (c *closeCounter) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := http.DefaultTransport.RoundTrip(r)
	if err == nil {
		c.opened.Add(1)
		resp.Body = &countedBody{resp.Body, &c.closed}
	}
	return resp, err
}

type countedBody struct {
	io.ReadCloser
	closed *atomic.Int32
}

func (b *countedBody) Close() error {
	b.closed.Add(1)
	return b.ReadCloser.Close()
}

// 5.
func TestEveryBodyIsClosed(t *testing.T) {
	counter := &closeCounter{}
	w := New()
	w.client.Transport = counter
	w.Check(context.Background(), serve(t, 200, `{"status": "ok"}`))

	if counter.opened.Load() == 0 || counter.opened.Load() != counter.closed.Load() {
		t.Errorf("opened %d response bodies, closed %d", counter.opened.Load(), counter.closed.Load())
	}
}

// 6.
func TestSaveReportsFailure(t *testing.T) {
	w := New()
	if err := w.Save(filepath.Join(t.TempDir(), "no-such-folder", "report.txt")); err == nil {
		t.Error("Save into a folder that doesn't exist returned nil")
	}
}

// 7.
func TestLoadURLsReadsEveryFile(t *testing.T) {
	var files []string
	for i := range 3 {
		f := filepath.Join(t.TempDir(), fmt.Sprintf("urls%d.txt", i))
		if err := os.WriteFile(f, fmt.Appendf(nil, "http://host%d\n", i), 0o644); err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	got, err := LoadURLs(files...)
	if err != nil || len(got) != 3 {
		t.Fatalf("got %v, %v; want 3 urls", got, err)
	}
}
