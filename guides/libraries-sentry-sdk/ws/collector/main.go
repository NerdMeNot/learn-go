// collector stands in for a Sentry server. It accepts the envelopes the SDK
// posts, keeps a one-line summary of each event, and prints them on GET /events
// (GET /count says how many).
// It is not Sentry: it stores nothing, groups nothing and tells nobody anything.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
)

type event struct {
	Message   string                       `json:"message"`
	Tags      map[string]string            `json:"tags"`
	User      struct{ ID string }          `json:"user"`
	Request   struct{ Method, URL string } `json:"request"`
	Exception json.RawMessage              `json:"exception"`
}

type exception struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// exceptions accepts both shapes the SDK may write: a bare list or {"values": [...]}.
func exceptions(raw json.RawMessage) []exception {
	var list []exception
	if json.Unmarshal(raw, &list) == nil {
		return list
	}
	var wrapped struct {
		Values []exception `json:"values"`
	}
	_ = json.Unmarshal(raw, &wrapped)
	return wrapped.Values
}

func summary(e event) string {
	what := "message " + e.Message
	// The SDK lists a wrapped error's chain with the root cause first.
	var chain []string
	for _, ex := range exceptions(e.Exception) {
		chain = append(chain, fmt.Sprintf("%s %q", ex.Type, ex.Value))
	}
	if len(chain) > 0 {
		what = strings.Join(chain, " > ")
	}
	req := "no request"
	if e.Request.URL != "" {
		path := e.Request.URL
		if u, err := url.Parse(path); err == nil {
			path = u.Path
		}
		req = e.Request.Method + " " + path
	}
	var tags []string
	for k, v := range e.Tags {
		tags = append(tags, k+"="+v)
	}
	sort.Strings(tags)
	user := e.User.ID
	if user == "" {
		user = "none"
	}
	return fmt.Sprintf("%s | %s | user=%s | tags=%s", what, req, user, strings.Join(tags, ","))
}

func main() {
	var mu sync.Mutex
	var lines []string

	http.HandleFunc("POST /api/{project}/envelope/", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		parts := bytes.Split(body, []byte("\n"))
		// An envelope is a header line, then pairs of (item header, item payload).
		for i := 1; i+1 < len(parts); i += 2 {
			var item struct{ Type string }
			if json.Unmarshal(parts[i], &item) != nil || item.Type != "event" {
				continue
			}
			var e event
			if err := json.Unmarshal(parts[i+1], &e); err != nil {
				log.Print(err)
				continue
			}
			mu.Lock()
			lines = append(lines, fmt.Sprintf("%d. %s", len(lines)+1, summary(e)))
			mu.Unlock()
		}
		w.Write([]byte(`{}`))
	})
	http.HandleFunc("GET /events", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if len(lines) == 0 {
			fmt.Fprintln(w, "(no events)")
		}
		for _, l := range lines {
			fmt.Fprintln(w, l)
		}
	})

	http.HandleFunc("GET /count", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		fmt.Fprintf(w, "%d events received\n", len(lines))
	})

	fmt.Println("collector listening on :9000")
	log.Fatal(http.ListenAndServe(":9000", nil))
}
