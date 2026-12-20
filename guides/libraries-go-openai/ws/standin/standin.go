// Package standin is a stand-in for api.openai.com: a local HTTP server that answers
// with whatever the program tells it to. There is no model behind it.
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
func New(handle func(w http.ResponseWriter, r *http.Request, n int)) *Server {
	s := &Server{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		s.mu.Lock()
		s.seen = append(s.seen, Request{r.Method, r.URL.Path, r.Header.Get("Authorization"), string(body)})
		n := len(s.seen)
		s.mu.Unlock()
		handle(w, r, n)
	}))
	return s
}

// Seen returns every request so far.
func (s *Server) Seen() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.seen...)
}

// Chat answers a Chat Completions request with one finished message.
func Chat(w http.ResponseWriter, text string) {
	w.Header().Set("content-type", "application/json")
	fmt.Fprintf(w, `{"id":"chatcmpl-stand-in","object":"chat.completion","created":1,"model":"gpt-4o-mini",`+
		`"choices":[{"index":0,"message":{"role":"assistant","content":%q},"finish_reason":"stop"}],`+
		`"usage":{"prompt_tokens":14,"completion_tokens":17,"total_tokens":31}}`, text)
}

// Responses answers a Responses API request with one finished message.
func Responses(w http.ResponseWriter, text string) {
	w.Header().Set("content-type", "application/json")
	fmt.Fprintf(w, `{"id":"resp_stand_in","object":"response","created_at":1,"status":"completed","model":"gpt-6.2-sol",`+
		`"output":[{"id":"msg_stand_in","type":"message","status":"completed","role":"assistant",`+
		`"content":[{"type":"output_text","text":%q}]}],`+
		`"usage":{"input_tokens":14,"output_tokens":17,"total_tokens":31}}`, text)
}

// Error answers with the API's error shape. headers are name, value pairs.
func Error(w http.ResponseWriter, status int, kind, message string, headers ...string) {
	for i := 0; i+1 < len(headers); i += 2 {
		w.Header().Set(headers[i], headers[i+1])
	}
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	fmt.Fprintf(w, `{"error":{"message":%q,"type":%q,"param":null,"code":null}}`, message, kind)
}

// StreamStart begins a server-sent-events answer.
func StreamStart(w http.ResponseWriter) {
	w.Header().Set("content-type", "text/event-stream")
}

// Chunk sends one Chat Completions stream chunk carrying a piece of text. A finish of ""
// means the answer is not finished.
func Chunk(w http.ResponseWriter, text, finish string) {
	f := "null"
	if finish != "" {
		f = fmt.Sprintf("%q", finish)
	}
	data(w, fmt.Sprintf(`{"id":"chatcmpl-stand-in","object":"chat.completion.chunk","created":1,"model":"gpt-4o-mini",`+
		`"choices":[{"index":0,"delta":{"content":%q},"finish_reason":%s}]}`, text, f))
}

// UsageChunk sends the extra last chunk that stream_options.include_usage asks for:
// token counts, and an empty choices array.
func UsageChunk(w http.ResponseWriter) {
	data(w, `{"id":"chatcmpl-stand-in","object":"chat.completion.chunk","created":1,"model":"gpt-4o-mini",`+
		`"choices":[],"usage":{"prompt_tokens":14,"completion_tokens":17,"total_tokens":31}}`)
}

// Done ends a stream the way the API does.
func Done(w http.ResponseWriter) {
	data(w, "[DONE]")
}

func data(w http.ResponseWriter, payload string) {
	fmt.Fprintf(w, "data: %s\n\n", payload)
	w.(http.Flusher).Flush()
}

// Abort drops the connection in the middle of the answer, without ending it.
func Abort(w http.ResponseWriter) {
	conn, _, err := w.(http.Hijacker).Hijack()
	if err == nil {
		conn.Close()
	}
}
