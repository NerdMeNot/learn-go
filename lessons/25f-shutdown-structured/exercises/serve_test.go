package serve

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func start(t *testing.T, ctx context.Context, d time.Duration, grace time.Duration) (string, chan struct{}, chan error) {
	t.Helper()
	arrived := make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(arrived)
		time.Sleep(d)
		io.WriteString(w, "done")
	})}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() { result <- Serve(ctx, srv, ln, grace) }()
	return "http://" + ln.Addr().String(), arrived, result
}

func get(url string) chan string {
	ch := make(chan string, 1)
	go func() {
		resp, err := http.Get(url)
		if err != nil {
			ch <- "error"
			return
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		ch <- string(b)
	}()
	return ch
}

func TestInFlightFinishes(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	url, arrived, result := start(t, ctx, 100*time.Millisecond, time.Second)
	reply := get(url)
	<-arrived
	cancel() // SIGTERM
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("Serve = %v, want nil after a clean shutdown", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Serve did not return")
	}
	if got := <-reply; got != "done" {
		t.Fatalf("the request in flight got %q, want \"done\"", got)
	}
}

func TestDoesNotReturnEarly(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	url, arrived, result := start(t, ctx, 200*time.Millisecond, time.Second)
	get(url)
	<-arrived
	cancel()
	select {
	case <-result:
		t.Fatal("Serve returned while a request was still in flight (Serve returns ErrServerClosed at once: wait for Shutdown)")
	case <-time.After(100 * time.Millisecond):
	}
	<-result
}

func TestGraceRunsOut(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	url, arrived, result := start(t, ctx, 5*time.Second, 50*time.Millisecond)
	reply := get(url)
	<-arrived
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Serve = %v, want context.DeadlineExceeded", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Serve kept waiting after the grace period: Close the server when Shutdown runs out")
	}
	if got := <-reply; got != "error" {
		t.Fatalf("the cut-off request got %q, want an error", got)
	}
}

func TestServeFails(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	ln.Close() // Serve fails at once on a closed listener
	err := Serve(context.Background(), &http.Server{}, ln, time.Second)
	if err == nil || errors.Is(err, http.ErrServerClosed) {
		t.Fatalf("Serve on a closed listener = %v, want the listener's error", err)
	}
}
