// Package voyage is where a hosted embedding model plugs in: the same rag.Embedder, over HTTP.
//
// It follows the request and response described on Anthropic's embeddings page
// (https://platform.claude.com/docs/en/build-with-claude/embeddings), which points to Voyage AI.
// IT HAS ONLY BEEN RUN AGAINST A STAND-IN SERVER (client_test.go). It has never talked to Voyage: no key was
// ever put near this code. Where this file says "documented" it means the page above; where it says "chosen"
// it means a number picked here that nobody has checked against the service.
package voyage

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"time"
)

// Client embeds texts with Voyage's HTTP API. The key is read from the environment by NewFromEnv and sent
// in one header; it is never printed, logged or put in an error.
type Client struct {
	BaseURL string // documented: "https://ai.mongodb.com/v1"
	Key     string
	Model   string        // "voyage-4"
	Batch   int           // texts per request; chosen: 64
	Timeout time.Duration // per request, retries not included; chosen: 30s
	Retries int           // extra attempts after a 429 or a 5xx; chosen: 3. Embedding creates nothing, so asking again is safe
	Backoff time.Duration // first wait; doubled each time; Retry-After wins when it asks for longer; chosen: 500ms
	HTTP    *http.Client
	sleep   func(context.Context, time.Duration) error
}

// NewFromEnv reads VOYAGE_API_KEY (and VOYAGE_BASE_URL, for a stand-in server). It never prints the key.
func NewFromEnv() (*Client, error) {
	key := os.Getenv("VOYAGE_API_KEY")
	if key == "" {
		return nil, errors.New("VOYAGE_API_KEY is not set")
	}
	base := os.Getenv("VOYAGE_BASE_URL")
	if base == "" {
		base = "https://ai.mongodb.com/v1"
	}
	return &Client{BaseURL: base, Key: key, Model: "voyage-4"}, nil
}

func (c *Client) Name() string { return c.Model }

type request struct {
	Input     []string `json:"input"`
	Model     string   `json:"model"`
	InputType string   `json:"input_type"`
}

type response struct {
	Data []struct {
		Embedding []float32 `json:"embedding"`
		Index     int       `json:"index"`
	} `json:"data"`
}

// Embed sends the texts in batches. "query" or "document" goes in input_type: the documentation says to
// set it for retrieval, and a vector made as a document is not the vector of the same text as a query.
func (c *Client) Embed(ctx context.Context, texts []string, query bool) ([][]float32, error) {
	batch := c.Batch
	if batch <= 0 {
		batch = 64
	}
	var out [][]float32
	for start := 0; start < len(texts); start += batch {
		end := min(start+batch, len(texts))
		part, err := c.one(ctx, texts[start:end], query)
		if err != nil {
			return nil, err
		}
		out = append(out, part...)
	}
	return out, nil
}

func (c *Client) one(ctx context.Context, texts []string, query bool) ([][]float32, error) {
	kind := "document"
	if query {
		kind = "query"
	}
	body, err := json.Marshal(request{texts, c.Model, kind})
	if err != nil {
		return nil, err
	}
	retries, wait := c.Retries, c.Backoff
	if retries == 0 && c.Retries == 0 {
		retries = 3
	}
	if wait <= 0 {
		wait = 500 * time.Millisecond
	}
	var lastErr error
	for attempt := 0; ; attempt++ {
		vecs, retryAfter, err := c.try(ctx, body, len(texts))
		if err == nil {
			return vecs, nil
		}
		lastErr = err
		var se *StatusError
		if !errors.As(err, &se) || !se.retryable() || attempt >= retries || ctx.Err() != nil {
			return nil, lastErr
		}
		d := wait << attempt
		if retryAfter > d {
			d = retryAfter
		}
		if err := c.pause(ctx, d); err != nil {
			return nil, fmt.Errorf("%w (while waiting to retry after: %v)", err, lastErr)
		}
	}
}

func (c *Client) pause(ctx context.Context, d time.Duration) error {
	if c.sleep != nil {
		return c.sleep(ctx, d)
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// StatusError is a response that was not 200.
type StatusError struct {
	Status int
	Body   string // the start of the body: the service's own explanation
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("embeddings: %d %s: %s", e.Status, http.StatusText(e.Status), e.Body)
}

func (e *StatusError) retryable() bool { return e.Status == 429 || e.Status >= 500 }

func (c *Client) try(ctx context.Context, body []byte, n int) ([][]float32, time.Duration, error) {
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", c.BaseURL+"/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Key)
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	res, err := hc.Do(req)
	if err != nil {
		return nil, 0, c.scrub(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 300))
		var ra time.Duration
		if s, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && s > 0 {
			ra = time.Duration(s) * time.Second
		}
		return nil, ra, &StatusError{res.StatusCode, string(bytes.TrimSpace(b))}
	}
	var r response
	if err := json.NewDecoder(io.LimitReader(res.Body, 64<<20)).Decode(&r); err != nil {
		return nil, 0, fmt.Errorf("embeddings: the response is not what was expected: %w", err)
	}
	sort.Slice(r.Data, func(a, b int) bool { return r.Data[a].Index < r.Data[b].Index })
	out := make([][]float32, len(r.Data))
	for i, d := range r.Data {
		out[i] = d.Embedding
		if len(d.Embedding) == 0 || len(d.Embedding) != len(r.Data[0].Embedding) {
			return nil, 0, errors.New("embeddings: vectors of different lengths, or empty")
		}
	}
	if len(out) != n {
		return nil, 0, fmt.Errorf("embeddings: asked for %d, got %d", n, len(out))
	}
	return out, 0, nil
}

// scrub makes sure an error from the HTTP stack cannot carry the key: net/http errors hold the URL, and a
// careless BaseURL could hold a secret in it.
func (c *Client) scrub(err error) error {
	if c.Key != "" && bytes.Contains([]byte(err.Error()), []byte(c.Key)) {
		return errors.New("embeddings: request failed (details withheld: they contained the key)")
	}
	return err
}
