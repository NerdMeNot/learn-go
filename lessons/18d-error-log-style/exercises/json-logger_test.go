package applog

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func lines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("not a JSON line: %q (%v)", line, err)
		}
		out = append(out, m)
	}
	return out
}

func TestJSONWithoutTime(t *testing.T) {
	var buf bytes.Buffer
	New(&buf, slog.LevelInfo).Info("started", "port", 8080)
	got := lines(t, &buf)
	if len(got) != 1 {
		t.Fatalf("got %d lines, want 1", len(got))
	}
	if _, ok := got[0]["time"]; ok {
		t.Error(`the line has a "time" key`)
	}
	if got[0]["msg"] != "started" || got[0]["level"] != "INFO" || got[0]["port"] != float64(8080) {
		t.Errorf("line = %v", got[0])
	}
}

func TestLevel(t *testing.T) {
	var buf bytes.Buffer
	logger := New(&buf, slog.LevelWarn)
	logger.Info("hidden")
	logger.Warn("shown")
	got := lines(t, &buf)
	if len(got) != 1 || got[0]["msg"] != "shown" {
		t.Errorf("at level Warn got %v, want only the Warn line", got)
	}
}

func TestForRequest(t *testing.T) {
	var buf bytes.Buffer
	logger := ForRequest(New(&buf, slog.LevelInfo), "r-1")
	logger.Info("a")
	logger.Info("b")
	for _, l := range lines(t, &buf) {
		if l["request_id"] != "r-1" {
			t.Errorf("line %v has no request_id r-1", l)
		}
	}
}
