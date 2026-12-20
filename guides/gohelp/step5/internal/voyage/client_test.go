package voyage

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// stand-in server: the request and response shapes the embeddings page describes. Nothing here has met Voyage.
type standIn struct {
	*httptest.Server
	requests   atomic.Int32
	seen       []request
	auth       []string
	script     []int // status codes to answer with first; then 200
	retryAfter string
}

func newStandIn(t *testing.T, script ...int) *standIn {
	s := &standIn{script: script}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := int(s.requests.Add(1))
		s.auth = append(s.auth, r.Header.Get("Authorization"))
		var req request
		json.NewDecoder(r.Body).Decode(&req)
		s.seen = append(s.seen, req)
		if r.URL.Path != "/embeddings" || r.Method != "POST" {
			http.NotFound(w, r)
			return
		}
		if n <= len(s.script) && s.script[n-1] != 200 {
			if s.retryAfter != "" {
				w.Header().Set("Retry-After", s.retryAfter)
			}
			w.WriteHeader(s.script[n-1])
			io.WriteString(w, `{"detail":"stand-in says no (key sk-visible-in-body?)"}`)
			return
		}
		// answer in REVERSE index order: the client must sort by index
		type item struct {
			Embedding []float32 `json:"embedding"`
			Index     int       `json:"index"`
		}
		var data []item
		for i := len(req.Input) - 1; i >= 0; i-- {
			data = append(data, item{[]float32{float32(len(req.Input[i])), 1, 0}, i})
		}
		json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	t.Cleanup(s.Close)
	return s
}

func client(s *standIn) *Client {
	c := &Client{BaseURL: s.URL, Key: "test-key-123", Model: "voyage-4"}
	c.sleep = func(ctx context.Context, d time.Duration) error { return ctx.Err() }
	return c
}

var bg = context.Background()

func TestEmbedBatchesAndOrders(t *testing.T) {
	s := newStandIn(t)
	c := client(s)
	c.Batch = 2
	var texts []string
	for _, w := range []string{"a", "bb", "ccc", "dddd", "eeeee"} {
		texts = append(texts, w)
	}
	v, err := c.Embed(bg, texts, false)
	if err != nil || len(v) != 5 {
		t.Fatalf("err=%v n=%d", err, len(v))
	}
	for i, vec := range v {
		if vec[0] != float32(len(texts[i])) {
			t.Errorf("vector %d belongs to another text: %v", i, vec)
		}
	}
	if s.requests.Load() != 3 {
		t.Errorf("%d requests for 5 texts at 2 a time", s.requests.Load())
	}
	if s.seen[0].InputType != "document" || s.seen[0].Model != "voyage-4" || s.auth[0] != "Bearer test-key-123" {
		t.Errorf("request: %+v auth %q", s.seen[0], s.auth[0])
	}
	c.Embed(bg, []string{"q"}, true)
	if s.seen[3].InputType != "query" {
		t.Errorf("a question must be sent as input_type query: %+v", s.seen[3])
	}
	if c.Name() != "voyage-4" {
		t.Error(c.Name())
	}
}

func TestRetriesWhatIsSafeToRetry(t *testing.T) {
	s := newStandIn(t, 429, 503, 200)
	s.retryAfter = "7"
	var waits []time.Duration
	c := client(s)
	c.sleep = func(ctx context.Context, d time.Duration) error { waits = append(waits, d); return nil }
	if _, err := c.Embed(bg, []string{"x"}, false); err != nil {
		t.Fatal(err)
	}
	if s.requests.Load() != 3 || len(waits) != 2 || waits[0] != 7*time.Second || waits[1] != 7*time.Second {
		t.Errorf("requests %d waits %v: Retry-After asks for longer than the backoff", s.requests.Load(), waits)
	}

	for _, code := range []int{400, 401, 403, 404, 422} {
		s := newStandIn(t, code, code)
		_, err := client(s).Embed(bg, []string{"x"}, false)
		var se *StatusError
		if !errors.As(err, &se) || se.Status != code || s.requests.Load() != 1 {
			t.Errorf("%d: err=%v requests=%d: a request that is wrong stays wrong", code, err, s.requests.Load())
		}
	}
	s = newStandIn(t, 500, 500, 500, 500, 500)
	c = client(s)
	_, err := c.Embed(bg, []string{"x"}, false)
	if err == nil || s.requests.Load() != 4 {
		t.Errorf("err=%v requests=%d, want 1 + 3 retries", err, s.requests.Load())
	}
}

func TestCancelDuringTheWaitStopsRetrying(t *testing.T) {
	s := newStandIn(t, 429, 429, 429)
	c := &Client{BaseURL: s.URL, Key: "k", Model: "m", Backoff: time.Hour}
	ctx, cancel := context.WithCancel(bg)
	time.AfterFunc(100*time.Millisecond, cancel)
	start := time.Now()
	_, err := c.Embed(ctx, []string{"x"}, false)
	if !errors.Is(err, context.Canceled) || time.Since(start) > 2*time.Second || s.requests.Load() != 1 {
		t.Errorf("err=%v after %v, %d requests", err, time.Since(start), s.requests.Load())
	}
}

func TestSlowServerIsGivenUpOn(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body) // the server notices a client that left only after the body has been read
		<-r.Context().Done()
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, Key: "k", Model: "m", Timeout: 100 * time.Millisecond, Retries: -1}
	start := time.Now()
	_, err := c.Embed(bg, []string{"x"}, false)
	if err == nil || time.Since(start) > 2*time.Second {
		t.Errorf("err=%v after %v", err, time.Since(start))
	}
}

func TestBadResponses(t *testing.T) {
	for name, body := range map[string]string{
		"not json":       `<html>`,
		"too few":        `{"data":[]}`,
		"empty vector":   `{"data":[{"embedding":[],"index":0}]}`,
		"uneven vectors": `{"data":[{"embedding":[1,2],"index":0},{"embedding":[1],"index":1}]}`,
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, body) }))
		_, err := (&Client{BaseURL: srv.URL, Key: "k", Model: "m"}).Embed(bg, []string{"a", "b"}, false)
		srv.Close()
		if err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestTheKeyIsNeverInAnError(t *testing.T) {
	c := &Client{BaseURL: "http://127.0.0.1:1/with-secret-sk-leak-me", Key: "sk-leak-me", Model: "m", Retries: -1}
	_, err := c.Embed(bg, []string{"x"}, false)
	if err == nil || strings.Contains(err.Error(), "sk-leak-me") {
		t.Errorf("err = %v", err)
	}
}

func TestNewFromEnv(t *testing.T) {
	t.Setenv("VOYAGE_API_KEY", "")
	if _, err := NewFromEnv(); err == nil || !strings.Contains(err.Error(), "VOYAGE_API_KEY") {
		t.Errorf("err = %v", err)
	}
	t.Setenv("VOYAGE_API_KEY", "abc")
	c, err := NewFromEnv()
	if err != nil || c.BaseURL != "https://ai.mongodb.com/v1" || c.Model != "voyage-4" || c.Key != "abc" {
		t.Errorf("%+v %v", c, err)
	}
}
