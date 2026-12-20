// Package standin is a stand-in for an Ollama server: a local HTTP server that answers
// POST /api/chat with whatever the program's script says. There is no model behind it.
package standin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

// Call is a tool call the stand-in makes on the model's behalf.
type Call struct {
	Name string
	Args map[string]any
}

// Reply is what the stand-in answers: some text, some tool calls, or both.
type Reply struct {
	Text  string
	Calls []Call
}

// Message is one message of the conversation, as the server received it.
type Message struct {
	Role      string `json:"role"`
	Content   string `json:"content"`
	ToolCalls []struct {
		Function struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		} `json:"function"`
	} `json:"tool_calls"`
}

// Request is what the server saw.
type Request struct {
	Model    string    `json:"model"`
	Stream   bool      `json:"stream"`
	Messages []Message `json:"messages"`
	Tools    []struct {
		Function struct {
			Name        string          `json:"name"`
			Description string          `json:"description"`
			Parameters  json.RawMessage `json:"parameters"`
		} `json:"function"`
	} `json:"tools"`
}

// Server is a running stand-in.
type Server struct {
	*httptest.Server
	mu   sync.Mutex
	seen []Request
}

// New starts a server. script runs for every chat request, with the number of that
// request (1 for the first, 2 for the second, and so on) and the request itself.
func New(script func(n int, req Request) Reply) *Server {
	s := &Server{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		s.mu.Lock()
		s.seen = append(s.seen, req)
		n := len(s.seen)
		s.mu.Unlock()
		reply := script(n, req)
		write(w, req, reply)
	}))
	return s
}

// Seen returns every chat request so far.
func (s *Server) Seen() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.seen...)
}

// Count is the number of chat requests so far.
func (s *Server) Count() int { return len(s.Seen()) }

// Last is the content of the last message in the request.
func (r Request) Last() Message { return r.Messages[len(r.Messages)-1] }

// write sends the reply as one JSON object, or, when the client asked to stream,
// as one JSON object per line with the text split into words.
func write(w http.ResponseWriter, req Request, reply Reply) {
	type fn struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	type toolCall struct {
		Function fn `json:"function"`
	}
	type msg struct {
		Role      string     `json:"role"`
		Content   string     `json:"content"`
		ToolCalls []toolCall `json:"tool_calls,omitempty"`
	}
	type line struct {
		Model   string `json:"model"`
		Message msg    `json:"message"`
		Done    bool   `json:"done"`
	}
	var calls []toolCall
	for _, c := range reply.Calls {
		calls = append(calls, toolCall{fn{c.Name, c.Args}})
	}
	enc := json.NewEncoder(w)
	if !req.Stream {
		w.Header().Set("Content-Type", "application/json")
		enc.Encode(line{req.Model, msg{"assistant", reply.Text, calls}, true})
		return
	}
	w.Header().Set("Content-Type", "application/x-ndjson")
	words := strings.SplitAfter(reply.Text, " ")
	for _, word := range words {
		if word != "" {
			enc.Encode(line{req.Model, msg{"assistant", word, nil}, false})
		}
	}
	enc.Encode(line{req.Model, msg{"assistant", "", calls}, true})
}
