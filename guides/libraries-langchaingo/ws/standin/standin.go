// Package standin is a stand-in for a chat model: a local HTTP server that speaks the
// Chat Completions shape and answers with the replies the program gives it, in order.
// There is no model behind it. After the last reply it repeats the last one.
package standin

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
)

// Request is what the server saw, decoded.
type Request struct {
	Path     string
	Model    string
	Stop     []string
	Messages []Message
}

// Message is one chat message.
type Message struct {
	Role    string
	Content string
}

// Server is a running stand-in.
type Server struct {
	*httptest.Server
	mu   sync.Mutex
	seen []Request
}

// New starts a server that answers request 1 with replies[0], request 2 with replies[1],
// and so on.
func New(replies ...string) *Server {
	s := &Server{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body struct {
			Model    string `json:"model"`
			Stop     []string
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.Unmarshal(raw, &body)
		req := Request{Path: r.URL.Path, Model: body.Model, Stop: body.Stop}
		for _, m := range body.Messages {
			req.Messages = append(req.Messages, Message{m.Role, m.Content})
		}
		s.mu.Lock()
		s.seen = append(s.seen, req)
		n := len(s.seen)
		s.mu.Unlock()

		i := n - 1
		if i >= len(replies) {
			i = len(replies) - 1
		}
		w.Header().Set("content-type", "application/json")
		fmt.Fprintf(w, `{"id":"chatcmpl-stand-in","object":"chat.completion","created":1,"model":"stand-in",`+
			`"choices":[{"index":0,"message":{"role":"assistant","content":%q},"finish_reason":"stop"}],`+
			`"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`, replies[i])
	}))
	return s
}

// Seen returns every request so far.
func (s *Server) Seen() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.seen...)
}
