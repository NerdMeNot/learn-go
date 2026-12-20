// Package standin is a stand-in for api.anthropic.com: a local HTTP server that answers
// POST /v1/messages with whatever the program tells it to. There is no model behind it.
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
	Method  string
	Path    string
	Version string
	Body    string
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
		s.seen = append(s.seen, Request{r.Method, r.URL.Path, r.Header.Get("anthropic-version"), string(body)})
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

const messageHead = `{"id":"msg_stand_in","type":"message","role":"assistant","model":"claude-sonnet-5-5",`

// Message answers with a finished message. blocks is the JSON array of content blocks.
func Message(w http.ResponseWriter, blocks string) {
	w.Header().Set("content-type", "application/json")
	fmt.Fprintf(w, `%s"content":%s,"stop_reason":"end_turn","stop_sequence":null,"usage":{"input_tokens":14,"output_tokens":31}}`, messageHead, blocks)
}

// Error answers with the API's error shape. headers are name, value pairs.
func Error(w http.ResponseWriter, status int, kind, message string, headers ...string) {
	for i := 0; i+1 < len(headers); i += 2 {
		w.Header().Set(headers[i], headers[i+1])
	}
	w.Header().Set("content-type", "application/json")
	w.Header().Set("request-id", "req_stand_in")
	w.WriteHeader(status)
	fmt.Fprintf(w, `{"type":"error","error":{"type":%q,"message":%q}}`, kind, message)
}

func event(w http.ResponseWriter, name, data string) {
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, data)
	w.(http.Flusher).Flush()
}

// StreamStart begins a streamed answer with one empty text block.
func StreamStart(w http.ResponseWriter) {
	w.Header().Set("content-type", "text/event-stream")
	event(w, "message_start", `{"type":"message_start","message":`+messageHead+`"content":[],"stop_reason":null,"stop_sequence":null,"usage":{"input_tokens":14,"output_tokens":1}}}`)
	event(w, "content_block_start", `{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`)
}

// StreamText sends one piece of the text.
func StreamText(w http.ResponseWriter, text string) {
	event(w, "content_block_delta", fmt.Sprintf(`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":%q}}`, text))
}

// StreamFinish ends the answer properly.
func StreamFinish(w http.ResponseWriter) {
	event(w, "content_block_stop", `{"type":"content_block_stop","index":0}`)
	event(w, "message_delta", `{"type":"message_delta","delta":{"stop_reason":"end_turn","stop_sequence":null},"usage":{"output_tokens":31}}`)
	event(w, "message_stop", `{"type":"message_stop"}`)
}

// StreamError sends an error event, which is how the API reports a failure after the answer has started.
func StreamError(w http.ResponseWriter, kind, message string) {
	event(w, "error", fmt.Sprintf(`{"type":"error","error":{"type":%q,"message":%q}}`, kind, message))
}
