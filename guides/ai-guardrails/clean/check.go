package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Result is what one check found out about one URL.
type Result struct {
	URL     string
	Up      bool
	Status  string // what the service says about itself: "ok", "degraded", ...
	Latency time.Duration
	Err     error
}

// Check asks url how it is. Services answer with JSON like {"status": "ok"}.
// It never panics and never returns early without a Result: a service that
// is down, slow or confused gets a Result with Err set.
func (w *Watcher) Check(ctx context.Context, url string) Result {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Result{URL: url, Err: err}
	}
	resp, err := w.client.Do(req)
	if err != nil {
		return Result{URL: url, Err: err}
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return Result{URL: url, Err: err}
	}
	var body map[string]any
	if err := json.Unmarshal(data, &body); err != nil {
		return Result{URL: url, Err: fmt.Errorf("not JSON: %w", err)}
	}
	status, ok := body["status"].(string)
	if !ok {
		return Result{URL: url, Err: errors.New(`no "status" string in the response`)}
	}
	return Result{
		URL:     url,
		Up:      resp.StatusCode == http.StatusOK && status == "ok",
		Status:  status,
		Latency: time.Since(start),
	}
}
