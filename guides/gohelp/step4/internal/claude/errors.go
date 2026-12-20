package claude

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

// Errors a call can end with. Test for them with errors.Is.
var (
	// ErrIdle: the stream had started, and then nothing (not even a ping) arrived for Timeouts.Idle.
	ErrIdle = errors.New("the stream went quiet")
	// ErrNoHeaders: no response headers within Timeouts.Header.
	ErrNoHeaders = errors.New("no response headers")
	// ErrAttemptTimeout: one attempt took longer than Timeouts.Attempt.
	ErrAttemptTimeout = errors.New("the attempt took too long")
	// ErrIncomplete: the stream ended without message_stop, and without an error event either.
	ErrIncomplete = errors.New("the stream ended before message_stop")
	// ErrMalformedToolCall: a tool_use whose input is not a JSON object, usually because the reply
	// hit max_tokens in the middle of it. Retrying the same request is not likely to help.
	ErrMalformedToolCall = errors.New("the model's tool call is not valid JSON")
	// ErrNoMessages: a request with no messages.
	ErrNoMessages = errors.New("a request needs at least one message")
)

// APIError is an error the API sent: as the body of a non-200 reply, or as an
// "event: error" inside a stream that had already said 200.
type APIError struct {
	Status      int    // 0 when it arrived as an event inside a stream
	Type        string // error.type, such as overloaded_error
	Code        string // error.details.error_code, when there is one
	Message     string
	RequestID   string
	RetryAfter  time.Duration // the retry-after header; 0 when there isn't one
	ShouldRetry *bool         // the x-should-retry header; nil when there isn't one
}

func (e *APIError) Error() string {
	id := ""
	if e.RequestID != "" {
		id = " (request " + e.RequestID + ")"
	}
	if e.Status == 0 {
		return fmt.Sprintf("%s: %s (sent as an event in the stream)%s", e.Type, e.Message, id)
	}
	return fmt.Sprintf("%d %s: %s%s", e.Status, e.Type, e.Message, id)
}

type errorBody struct {
	Error struct {
		Type    string `json:"type"`
		Message string `json:"message"`
		Details struct {
			ErrorCode string `json:"error_code"`
		} `json:"details"`
	} `json:"error"`
	RequestID string `json:"request_id"`
}

// errorFromResponse reads the body of a non-200 reply.
func errorFromResponse(resp *http.Response) *APIError {
	e := &APIError{Status: resp.StatusCode, RequestID: resp.Header.Get("request-id")}
	var b errorBody
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&b) != nil {
		e.Type, e.Message = "unknown", resp.Status // not JSON: a proxy in the middle, perhaps
	} else {
		e.Type, e.Code, e.Message = b.Error.Type, b.Error.Details.ErrorCode, b.Error.Message
		if b.RequestID != "" {
			e.RequestID = b.RequestID
		}
	}
	if v := resp.Header.Get("retry-after"); v != "" {
		if secs, err := strconv.Atoi(v); err == nil {
			e.RetryAfter = time.Duration(secs) * time.Second
		} else if t, err := http.ParseTime(v); err == nil { // the other form retry-after may take: a date
			e.RetryAfter = max(0, time.Until(t))
		}
	}
	if v, err := strconv.ParseBool(resp.Header.Get("x-should-retry")); err == nil {
		e.ShouldRetry = &v
	}
	return e
}

// errorFromEvent reads the data of an "event: error".
func errorFromEvent(data string) *APIError {
	var b errorBody
	if json.Unmarshal([]byte(data), &b) != nil {
		return &APIError{Type: "unknown", Message: data}
	}
	return &APIError{Type: b.Error.Type, Code: b.Error.Details.ErrorCode, Message: b.Error.Message}
}

// permanent marks an error that no retry can fix (our own bug, a bad request).
type permanent struct{ err error }

func (p permanent) Error() string { return p.err.Error() }
func (p permanent) Unwrap() error { return p.err }

// Retryable says whether another attempt at the same request has a chance. It looks at the error
// alone; whether the answer is already on the screen is the caller's business, and Client does that.
//
// The order of the checks is the point: first believe x-should-retry, then refuse the spend-cap code,
// then look at the type.
func Retryable(err error) bool {
	var api *APIError
	if errors.As(err, &api) {
		switch {
		case api.ShouldRetry != nil: // the server says so: believe it
			return *api.ShouldRetry
		case api.Code == "enforced_spend_limit_reached": // a 429 that waiting won't fix
			return false
		}
		switch api.Type {
		case "rate_limit_error", "overloaded_error", "api_error", "timeout_error":
			return true
		}
		return api.Status >= 500 // a status we don't have a name for, but 5xx is the server's problem
	}
	var p permanent
	if errors.As(err, &p) || errors.Is(err, ErrMalformedToolCall) {
		return false
	}
	// Not an API error: a refused connection, a reset, a stalled stream. Being cancelled is not retryable.
	return !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded)
}
