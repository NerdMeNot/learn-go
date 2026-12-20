// Package fakees is a stand-in for an Elasticsearch server, so the programs
// on the page can run without one. It speaks just enough of the HTTP API for
// the calls on the page: index a document, get it back, search one field.
// It is not Elasticsearch and it knows nothing about analysis or scoring.
package fakees

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

// Server is the stand-in. Docs holds what was indexed, by index and id.
type Server struct {
	*httptest.Server
	mu   sync.Mutex
	docs map[string]map[string]json.RawMessage
}

// New starts a stand-in with a "notes" index. When product is false it
// leaves out the X-Elastic-Product header that a real Elasticsearch sends.
func New(product bool) *Server {
	s := &Server{docs: map[string]map[string]json.RawMessage{"notes": {}}}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if product {
			w.Header().Set("X-Elastic-Product", "Elasticsearch")
		}
		w.Header().Set("Content-Type", "application/json")
		s.mu.Lock()
		defer s.mu.Unlock()
		s.serve(w, r)
	}))
	return s
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	index := parts[0]
	idx, ok := s.docs[index]
	switch {
	case !ok:
		w.WriteHeader(404)
		io.WriteString(w, `{"error":{"type":"index_not_found_exception","reason":"no such index [`+index+`]"},"status":404}`)
	case len(parts) == 3 && parts[1] == "_doc" && (r.Method == "PUT" || r.Method == "POST"):
		body, _ := io.ReadAll(r.Body)
		idx[parts[2]] = body
		w.WriteHeader(201)
		io.WriteString(w, `{"_index":"`+index+`","_id":"`+parts[2]+`","result":"created"}`)
	case len(parts) == 3 && parts[1] == "_doc" && r.Method == "GET":
		src, found := idx[parts[2]]
		if !found {
			w.WriteHeader(404)
			io.WriteString(w, `{"_index":"`+index+`","_id":"`+parts[2]+`","found":false}`)
			return
		}
		io.WriteString(w, `{"_index":"`+index+`","_id":"`+parts[2]+`","found":true,"_source":`+string(src)+`}`)
	case len(parts) == 2 && parts[1] == "_search":
		s.search(w, r, index, idx)
	default:
		w.WriteHeader(400)
		io.WriteString(w, `{"error":{"type":"illegal_argument_exception","reason":"the stand-in does not know this call"},"status":400}`)
	}
}

// search looks for the word in query.match.<field>.query and returns every
// document whose field contains it.
func (s *Server) search(w http.ResponseWriter, r *http.Request, index string, idx map[string]json.RawMessage) {
	var req struct {
		Query struct {
			Match map[string]struct {
				Query string `json:"query"`
			} `json:"match"`
		} `json:"query"`
	}
	body, _ := io.ReadAll(r.Body)
	json.Unmarshal(body, &req)
	var hits []string
	for id, src := range idx {
		var doc map[string]any
		json.Unmarshal(src, &doc)
		for field, m := range req.Query.Match {
			text, _ := doc[field].(string)
			if strings.Contains(strings.ToLower(text), strings.ToLower(m.Query)) {
				hits = append(hits, `{"_index":"`+index+`","_id":"`+id+`","_score":1,"_source":`+string(src)+`}`)
			}
		}
	}
	io.WriteString(w, `{"took":1,"timed_out":false,"hits":{"total":{"value":`+itoa(len(hits))+`,"relation":"eq"},"hits":[`+strings.Join(hits, ",")+`]}}`)
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
