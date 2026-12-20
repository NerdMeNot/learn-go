// Package standin is a stand-in for api.openai.com: a local HTTP server that answers
// POST /v1/responses with whatever the program tells it to. There is no model behind it.
package standin

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
)

// Request is what the server saw.
type Request struct {
	Method string
	Path   string
	Auth   string
	Body   string
}

// Server is a running stand-in.
type Server struct {
	*httptest.Server
	mu   sync.Mutex
	seen []Request
}

// New starts a server. handle runs for every request, with the number of that
// request (1 for the first, 2 for the second, and so on).
func New(handle func(w http.ResponseWriter, n int)) *Server {
	s := &Server{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		s.mu.Lock()
		s.seen = append(s.seen, Request{r.Method, r.URL.Path, r.Header.Get("Authorization"), string(body)})
		n := len(s.seen)
		s.mu.Unlock()
		handle(w, n)
	}))
	return s
}

// Seen returns every request so far.
func (s *Server) Seen() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.seen...)
}

// Count is the number of requests so far.
func (s *Server) Count() int { return len(s.Seen()) }

// BaseURL is what a client should use as its base URL.
func (s *Server) BaseURL() string { return s.URL + "/v1" }

const head = `{"id":"resp_stand_in","object":"response","created_at":1767225600,"model":"stand-in",`

const usage = `"usage":{"input_tokens":14,"output_tokens":31,"total_tokens":45}}`

// Text answers with a finished response holding one text message.
func Text(w http.ResponseWriter, text string) {
	w.Header().Set("content-type", "application/json")
	fmt.Fprintf(w, `%s"status":"completed","output":[{"type":"message","id":"msg_stand_in","status":"completed","role":"assistant","content":[{"type":"output_text","text":%q,"annotations":[]}]}],%s`, head, text, usage)
}

// Incomplete answers with a response that stopped because it ran out of output tokens.
func Incomplete(w http.ResponseWriter, text string) {
	w.Header().Set("content-type", "application/json")
	fmt.Fprintf(w, `%s"status":"incomplete","incomplete_details":{"reason":"max_output_tokens"},"output":[{"type":"message","id":"msg_stand_in","status":"incomplete","role":"assistant","content":[{"type":"output_text","text":%q,"annotations":[]}]}],%s`, head, text, usage)
}

// ToolCall answers with a response whose only output is a call to a function.
func ToolCall(w http.ResponseWriter, name, arguments string) {
	w.Header().Set("content-type", "application/json")
	fmt.Fprintf(w, `%s"status":"completed","output":[{"type":"function_call","id":"fc_stand_in","call_id":"call_stand_in","status":"completed","name":%q,"arguments":%q}],%s`, head, name, arguments, usage)
}

// Error answers with the API's error shape.
func Error(w http.ResponseWriter, status int, kind, code, message string) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	fmt.Fprintf(w, `{"error":{"message":%q,"type":%q,"param":null,"code":%q}}`, message, kind, code)
}
