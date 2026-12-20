package hook

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeReceiver answers with the given statuses in order (the last one repeats)
// and remembers the Idempotency-Key of every request it saw.
type fakeReceiver struct {
	mu       sync.Mutex
	statuses []int
	keys     []string
	srv      *httptest.Server
}

func newReceiver(t *testing.T, statuses ...int) *fakeReceiver {
	t.Helper()
	f := &fakeReceiver{statuses: statuses}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		i := len(f.keys)
		f.keys = append(f.keys, r.Header.Get("Idempotency-Key"))
		if i >= len(f.statuses) {
			i = len(f.statuses) - 1
		}
		w.WriteHeader(f.statuses[i])
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeReceiver) hits() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.keys)
}

// senderFor returns a Sender whose waits are recorded instead of slept.
func senderFor(f *fakeReceiver, waits *[]time.Duration) *Sender {
	return &Sender{
		Client: f.srv.Client(),
		Sleep:  func(d time.Duration) { *waits = append(*waits, d) },
	}
}

// "A 503, then another 503, then a 200 is delivered, in three requests."
func TestRetriesServerErrorsThenSucceeds(t *testing.T) {
	f := newReceiver(t, 503, 503, 200)
	var waits []time.Duration
	if err := senderFor(f, &waits).Send(f.srv.URL, []byte(`{}`)); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if f.hits() != 3 {
		t.Fatalf("requests = %d, want 3", f.hits())
	}
}

// "A 429 is retried too."
func TestRetriesTooManyRequests(t *testing.T) {
	f := newReceiver(t, 429, 200)
	var waits []time.Duration
	if err := senderFor(f, &waits).Send(f.srv.URL, []byte(`{}`)); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if f.hits() != 2 {
		t.Fatalf("requests = %d, want 2", f.hits())
	}
}

// "A 400 is sent once. The customer's server understood us and said no."
func TestClientErrorIsSentOnce(t *testing.T) {
	f := newReceiver(t, 400)
	var waits []time.Duration
	if err := senderFor(f, &waits).Send(f.srv.URL, []byte(`{}`)); err == nil {
		t.Fatal("want an error for a 400, got nil")
	}
	if f.hits() != 1 {
		t.Fatalf("requests = %d, want 1", f.hits())
	}
}

// "Every attempt of one event carries the same Idempotency-Key,
// because the receiver uses it to drop duplicates."
func TestSameKeyOnEveryAttempt(t *testing.T) {
	f := newReceiver(t, 500, 500, 200)
	var waits []time.Duration
	if err := senderFor(f, &waits).Send(f.srv.URL, []byte(`{}`)); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if f.keys[0] == "" {
		t.Fatal("no Idempotency-Key header was sent")
	}
	for i, k := range f.keys {
		if k != f.keys[0] {
			t.Fatalf("attempt %d sent key %q, attempt 1 sent %q", i+1, k, f.keys[0])
		}
	}
}

// "Two different events never share a key."
func TestNewKeyForEachSend(t *testing.T) {
	f := newReceiver(t, 200)
	var waits []time.Duration
	s := senderFor(f, &waits)
	_ = s.Send(f.srv.URL, []byte(`{"n":1}`))
	_ = s.Send(f.srv.URL, []byte(`{"n":2}`))
	if f.keys[0] == "" || f.keys[0] == f.keys[1] {
		t.Fatalf("keys = %q, want two different non-empty keys", f.keys)
	}
}

// "Three attempts at most, waiting 1s and then 2s, because a request
// handler is waiting for this. Then the error says it gave up."
func TestGivesUpAfterThreeAttempts(t *testing.T) {
	f := newReceiver(t, 503)
	var waits []time.Duration
	err := senderFor(f, &waits).Send(f.srv.URL, []byte(`{}`))
	if err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("err = %v, want an error that mentions the 503", err)
	}
	if f.hits() != 3 {
		t.Fatalf("requests = %d, want 3", f.hits())
	}
	want := []time.Duration{time.Second, 2 * time.Second}
	if len(waits) != 2 || waits[0] != want[0] || waits[1] != want[1] {
		t.Fatalf("waits = %v, want %v", waits, want)
	}
}
