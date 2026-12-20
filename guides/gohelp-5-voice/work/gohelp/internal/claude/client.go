package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// Timeouts gives every phase of a call its own clock, because each phase fails in its own way.
// There is deliberately no http.Client.Timeout anywhere: it covers reading the body, and a stream
// is the body, so it would kill a healthy answer for being long.
type Timeouts struct {
	Connect time.Duration // dialing the server
	TLS     time.Duration // the TLS handshake
	Header  time.Duration // streams only: from sending the request to the response headers. A blocking call has no such clock: its headers come when the whole answer exists. Use Attempt for it.
	Idle    time.Duration // streams only: the longest silence once the stream has started. Every event, pings included, restarts it.
	Attempt time.Duration // one attempt, whole (0: no limit). Stream attempts usually leave this at 0 and use Idle.
	Total   time.Duration // the whole call, every attempt and every wait between them (0: no limit)
}

// DefaultTimeouts are the numbers gohelp uses.
func DefaultTimeouts() Timeouts {
	return Timeouts{Connect: 10 * time.Second, TLS: 10 * time.Second, Header: 30 * time.Second, Idle: 30 * time.Second, Total: 5 * time.Minute}
}

// Retry says how failed attempts are repeated.
type Retry struct {
	MaxAttempts int           // attempts, the first one included. 1 means never retry.
	BaseBackoff time.Duration // the first attempt's backoff ceiling; it doubles each attempt
	MaxBackoff  time.Duration // the ceiling stops doubling here
	// Jitter picks the wait, given the ceiling. nil means a random time between 0 and the ceiling
	// ("full jitter"), so that a crowd of clients does not come back together. Tests replace it.
	Jitter func(ceiling time.Duration) time.Duration
	// Sleep waits d, or returns early with an error when ctx ends. nil means a timer. Tests replace it.
	Sleep func(ctx context.Context, d time.Duration) error
}

// RetryEvent is what OnRetry is told before each wait.
type RetryEvent struct {
	Attempt int // the attempt that just failed, from 1
	Err     error
	Wait    time.Duration
	Why     string // how the wait was chosen: "as retry-after says", or "a random time up to ..."
}

// Client talks to the Messages API. Make one with New or NewFromEnv, change the exported fields
// before the first call, and share it between goroutines.
type Client struct {
	BaseURL   string
	APIKey    string
	Model     string // used when a Request has none
	MaxTokens int    // used when a Request has none
	Timeouts  Timeouts
	Retry     Retry
	// OnRetry, if set, is called before each wait. It is how a CLI says "trying again in 2s".
	OnRetry func(RetryEvent)
	// HTTP, if set, is used as it is (and then Timeouts.Connect and TLS do nothing).
	HTTP *http.Client

	once sync.Once
	hc   *http.Client
}

// New makes a client with the defaults: the DefaultModel, four attempts, DefaultTimeouts.
func New(baseURL, apiKey string) *Client {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	return &Client{
		BaseURL:   strings.TrimRight(baseURL, "/"),
		APIKey:    apiKey,
		Model:     DefaultModel,
		MaxTokens: 4096,
		Timeouts:  DefaultTimeouts(),
		Retry:     Retry{MaxAttempts: 4, BaseBackoff: 500 * time.Millisecond, MaxBackoff: 8 * time.Second},
	}
}

// NewFromEnv reads ANTHROPIC_BASE_URL (default https://api.anthropic.com) and ANTHROPIC_API_KEY.
// That is all it takes to point the same program at a stand-in server: fakeclaude accepts any
// non-empty key. The key is never printed or logged by this package.
func NewFromEnv() (*Client, error) {
	key := os.Getenv("ANTHROPIC_API_KEY")
	if key == "" {
		return nil, errors.New("ANTHROPIC_API_KEY is not set (against fakeclaude, any non-empty value will do)")
	}
	return New(os.Getenv("ANTHROPIC_BASE_URL"), key), nil
}

func (c *Client) httpClient() *http.Client {
	c.once.Do(func() {
		if c.HTTP != nil {
			c.hc = c.HTTP
			return
		}
		c.hc = &http.Client{ // no Timeout field: that one covers the body too
			Transport: &http.Transport{
				Proxy:               http.ProxyFromEnvironment,
				DialContext:         (&net.Dialer{Timeout: c.Timeouts.Connect}).DialContext,
				TLSHandshakeTimeout: c.Timeouts.TLS,
				MaxIdleConns:        10,
				IdleConnTimeout:     90 * time.Second,
				// No ResponseHeaderTimeout either: it would apply to blocking calls too, where the
				// headers wait for the whole answer. Stream attempts run their own header clock.
			},
		}
	})
	return c.hc
}

// Stream sends the request with "stream": true and calls onText with each piece of text as it
// arrives (onText may be nil). It returns the assembled Response. If the call fails part-way the
// Response is still returned, with what had arrived.
//
// A failed attempt is retried when that is safe: when Retryable says so, and when no text has been
// handed to onText yet (a second attempt would print the answer twice, or glue a different answer onto the
// first). An error event inside the stream counts as a failure; the 200 status line that came before it does not.
func (c *Client) Stream(ctx context.Context, req Request, onText func(delta string)) (*Response, error) {
	return c.do(ctx, req, true, onText)
}

// Complete sends the request without streaming and waits for the whole answer. Use Stream for
// anything long: a blocking call is a long silence on one connection, and some networks drop those.
func (c *Client) Complete(ctx context.Context, req Request) (*Response, error) {
	return c.do(ctx, req, false, nil)
}

func (c *Client) body(req Request, stream bool) ([]byte, error) {
	if len(req.Messages) == 0 {
		return nil, permanent{ErrNoMessages}
	}
	if req.Model == "" {
		req.Model = c.Model
	}
	if req.MaxTokens == 0 {
		req.MaxTokens = c.MaxTokens
	}
	wire := struct {
		Model     string    `json:"model"`
		MaxTokens int       `json:"max_tokens"`
		Stream    bool      `json:"stream"`
		System    string    `json:"system,omitempty"`
		Messages  []Message `json:"messages"`
		Tools     []ToolDef `json:"tools,omitempty"`
	}{req.Model, req.MaxTokens, stream, req.System, req.Messages, req.Tools}
	b, err := json.Marshal(wire)
	if err != nil {
		return nil, permanent{err}
	}
	return b, nil
}

func (c *Client) do(ctx context.Context, req Request, stream bool, onText func(string)) (*Response, error) {
	body, err := c.body(req, stream)
	if err != nil {
		return nil, err
	}
	if t := c.Timeouts.Total; t > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeoutCause(ctx, t, fmt.Errorf("the whole call took longer than %s: %w", t, context.DeadlineExceeded))
		defer cancel()
	}
	maxAttempts := max(1, c.Retry.MaxAttempts)
	for n := 1; ; n++ {
		resp, shown, err := c.attempt(ctx, body, stream, onText)
		if err == nil {
			return resp, nil
		}
		switch {
		case ctx.Err() != nil: // Ctrl-C, or the whole-call deadline: say which, and stop
			return resp, context.Cause(ctx)
		case shown: // the text is on the screen; a second attempt would show it all again
			return resp, fmt.Errorf("%w (not retried: part of the answer was already shown)", err)
		case !Retryable(err):
			return resp, err
		case n >= maxAttempts:
			return resp, fmt.Errorf("%w (after %d attempts)", err, n)
		}
		wait, why := c.backoff(n, err)
		if dl, ok := ctx.Deadline(); ok && wait > time.Until(dl) {
			return resp, fmt.Errorf("%w (not retried: waiting %s would pass the deadline of the whole call)", err, wait.Round(time.Millisecond))
		}
		if c.OnRetry != nil {
			c.OnRetry(RetryEvent{Attempt: n, Err: err, Wait: wait, Why: why})
		}
		if err := c.sleep(ctx, wait); err != nil { // a bare time.Sleep would ignore Ctrl-C for the whole wait
			return resp, context.Cause(ctx)
		}
	}
}

// backoff says how long to wait: what retry-after says, or a random time that doubles each attempt
// up to a ceiling.
func (c *Client) backoff(n int, err error) (time.Duration, string) {
	var api *APIError
	if errors.As(err, &api) && api.RetryAfter > 0 {
		return api.RetryAfter, fmt.Sprintf("%s, as retry-after says", api.RetryAfter)
	}
	base, maxB := c.Retry.BaseBackoff, c.Retry.MaxBackoff
	if base <= 0 {
		base = 500 * time.Millisecond
	}
	if maxB <= 0 {
		maxB = 8 * time.Second
	}
	ceiling := min(maxB, base<<min(n-1, 20))
	jitter := c.Retry.Jitter
	if jitter == nil {
		jitter = func(c time.Duration) time.Duration { return rand.N(c) }
	}
	return jitter(ceiling), fmt.Sprintf("a random time up to %s (no retry-after)", ceiling)
}

func (c *Client) sleep(ctx context.Context, d time.Duration) error {
	if c.Retry.Sleep != nil {
		return c.Retry.Sleep(ctx, d)
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

// attempt makes one request. shown reports whether any text reached onText.
func (c *Client) attempt(parent context.Context, body []byte, stream bool, onText func(string)) (resp *Response, shown bool, err error) {
	// A context that can say why it was cancelled: without the cause, a stalled stream, a timeout and
	// a Ctrl-C would all read "context canceled".
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)
	if t := c.Timeouts.Attempt; t > 0 {
		var stop context.CancelFunc
		ctx, stop = context.WithTimeoutCause(ctx, t, fmt.Errorf("%w: longer than %s", ErrAttemptTimeout, t))
		defer stop()
	}
	resp = &Response{}
	// why swaps a bare "context canceled" for the reason we cancelled.
	why := func(err error) error {
		if err != nil && ctx.Err() != nil {
			return context.Cause(ctx)
		}
		return err
	}

	hreq, err := http.NewRequestWithContext(ctx, "POST", c.BaseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return resp, false, permanent{err}
	}
	hreq.Header.Set("content-type", "application/json")
	hreq.Header.Set("anthropic-version", Version)
	hreq.Header.Set("authorization", "Bearer "+c.APIKey) // x-api-key still works, as a legacy fallback
	hreq.Header.Set("user-agent", "gohelp/0.1")
	if stream {
		hreq.Header.Set("accept", "text/event-stream")
	}

	var gotHeaders *time.Timer
	if stream && c.Timeouts.Header > 0 {
		gotHeaders = time.AfterFunc(c.Timeouts.Header, func() {
			cancel(fmt.Errorf("%w: none after %s", ErrNoHeaders, c.Timeouts.Header))
		})
	}
	hresp, err := c.httpClient().Do(hreq)
	if gotHeaders != nil {
		gotHeaders.Stop()
	}
	if err != nil {
		return resp, false, why(err)
	}
	defer hresp.Body.Close()
	resp.RequestID = hresp.Header.Get("request-id")
	if hresp.StatusCode != http.StatusOK {
		return resp, false, errorFromResponse(hresp)
	}

	if !stream {
		err = readMessage(hresp.Body, resp)
		return resp, false, why(err)
	}
	var quiet *time.Timer
	if idle := c.Timeouts.Idle; idle > 0 {
		errIdle := fmt.Errorf("%w: nothing arrived for %s", ErrIdle, idle)
		quiet = time.AfterFunc(idle, func() { cancel(errIdle) })
		defer quiet.Stop()
	}
	err = readStream(hresp.Body, resp, quiet, c.Timeouts.Idle, func(s string) {
		shown = true
		if onText != nil {
			onText(s)
		}
	})
	return resp, shown, why(err)
}

// readMessage decodes the JSON reply of a blocking call.
func readMessage(r io.Reader, resp *Response) error {
	var m struct {
		ID         string  `json:"id"`
		Model      string  `json:"model"`
		Content    []Block `json:"content"`
		StopReason string  `json:"stop_reason"`
		Usage      Usage   `json:"usage"`
	}
	if err := json.NewDecoder(r).Decode(&m); err != nil {
		return err
	}
	resp.ID, resp.Model, resp.Content, resp.StopReason, resp.Usage = m.ID, m.Model, m.Content, m.StopReason, m.Usage
	for _, b := range m.Content {
		if b.Type == TypeToolUse && !isObject(b.Input) {
			return fmt.Errorf("%w: tool %q, input %s", ErrMalformedToolCall, b.Name, b.Input)
		}
	}
	return nil
}

func isObject(b json.RawMessage) bool {
	var m map[string]json.RawMessage
	return json.Unmarshal(b, &m) == nil && m != nil
}
