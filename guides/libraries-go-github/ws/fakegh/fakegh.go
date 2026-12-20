// Package fakegh is a small stand-in for a few GitHub REST endpoints, so the
// programs on the page can run without an account or a token. It is not
// GitHub: the organisation "acme" and everything in it is made up, and the
// server only answers the five paths below, the way GitHub's documentation
// says the real ones do.
package fakegh

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"time"
)

// Server is an httptest server that counts the requests it receives.
type Server struct {
	*httptest.Server
	hits  atomic.Int64
	stats atomic.Int64
}

// Hits returns how many requests have reached the server.
func (s *Server) Hits() int64 { return s.hits.Load() }

// New starts the server. Close it when you are done.
func New() *Server {
	s := &Server{}
	mux := http.NewServeMux()

	// One repository with a description and one whose description is null.
	mux.HandleFunc("GET /repos/acme/widgets", s.handle(func(w http.ResponseWriter, r *http.Request) {
		reply(w, map[string]any{
			"id": 1, "name": "widgets", "full_name": "acme/widgets",
			"description": "Small parts for big machines", "language": "Go",
			"stargazers_count": 120, "default_branch": "main",
			"license": map[string]any{"key": "mit", "spdx_id": "MIT"},
		})
	}))
	mux.HandleFunc("GET /repos/acme/gadgets", s.handle(func(w http.ResponseWriter, r *http.Request) {
		reply(w, map[string]any{
			"id": 2, "name": "gadgets", "full_name": "acme/gadgets",
			"description": nil, "language": nil, "stargazers_count": 3,
			"default_branch": "main", "license": nil,
		})
	}))

	// 45 repositories, served 30 to a page unless per_page says otherwise.
	mux.HandleFunc("GET /orgs/acme/repos", s.handle(func(w http.ResponseWriter, r *http.Request) {
		const total = 45
		page, per := number(r, "page", 1), number(r, "per_page", 30)
		start := min((page-1)*per, total)
		end := min(start+per, total)
		last := (total + per - 1) / per
		base := "http://" + r.Host + "/orgs/acme/repos"
		if end < total {
			w.Header().Set("Link", fmt.Sprintf(`<%s?page=%d&per_page=%d>; rel="next", <%s?page=%d&per_page=%d>; rel="last"`,
				base, page+1, per, base, last, per))
		}
		repos := []map[string]any{}
		for i := start + 1; i <= end; i++ {
			repos = append(repos, map[string]any{"id": 100 + i, "name": fmt.Sprintf("repo-%02d", i), "full_name": fmt.Sprintf("acme/repo-%02d", i)})
		}
		reply(w, repos)
	}))

	// Five issues, three of which are really pull requests.
	mux.HandleFunc("GET /repos/acme/widgets/issues", s.handle(func(w http.ResponseWriter, r *http.Request) {
		pr := map[string]any{"url": "http://" + r.Host + "/repos/acme/widgets/pulls/1"}
		reply(w, []map[string]any{
			{"number": 5, "title": "Add a cog", "state": "open", "pull_request": pr},
			{"number": 4, "title": "Cog squeaks", "state": "open"},
			{"number": 3, "title": "Fix the spring", "state": "open", "pull_request": pr},
			{"number": 2, "title": "Docs for gears", "state": "open", "pull_request": pr},
			{"number": 1, "title": "Gear slips", "state": "open"},
		})
	}))

	// Statistics: the first request starts a job and gets 202, the next works.
	mux.HandleFunc("GET /repos/acme/widgets/stats/contributors", s.handle(func(w http.ResponseWriter, r *http.Request) {
		if s.stats.Add(1) == 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusAccepted)
			w.Write([]byte("{}"))
			return
		}
		reply(w, []map[string]any{
			{"total": 31, "author": map[string]any{"login": "ada"}},
			{"total": 12, "author": map[string]any{"login": "grace"}},
		})
	}))

	// A repository whose answer is always "you have used your requests".
	mux.HandleFunc("GET /repos/acme/busy", func(w http.ResponseWriter, r *http.Request) {
		s.hits.Add(1)
		w.Header().Set("X-RateLimit-Limit", "60")
		w.Header().Set("X-RateLimit-Remaining", "0")
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(time.Hour).Unix(), 10))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"message":"API rate limit exceeded"}`))
	})

	s.Server = httptest.NewServer(mux)
	return s
}

// handle counts the request and adds the rate limit headers GitHub sends.
func (s *Server) handle(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.hits.Add(1)
		w.Header().Set("X-RateLimit-Limit", "60")
		w.Header().Set("X-RateLimit-Remaining", "59")
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(time.Hour).Unix(), 10))
		h(w, r)
	}
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func number(r *http.Request, name string, fallback int) int {
	if n, err := strconv.Atoi(r.URL.Query().Get(name)); err == nil && n > 0 {
		return n
	}
	return fallback
}
