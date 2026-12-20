// Package fakeweb is a small web for crawlers to break against, all on localhost.
//
// Three hosts, each an httptest server: "a" has 2,000 pages, "b" and "c" 300 each.
// Every page is the same on every run. Pages link down a tree (so all of them can be
// reached), across to other pages and back home (so there are cycles), and now and then
// to another host. One page in ten is slow (25ms). One page, c/hang (linked from c/p/1),
// never answers: it waits until the client gives up.
//
// The web counts what it serves, so a program can ask how often a page was fetched,
// how many requests a host had at once, and how many came in any one second.
package fakeweb

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Web is the whole fake internet: three hosts and their counters.
type Web struct {
	hosts map[string]*host // by name
	names map[string]string
	quit  chan struct{}

	mu        sync.Mutex
	hits      map[string]int // "a/p/7" -> times served
	inFlight  map[string]int
	peak      map[string]int
	arrivals  map[string][]time.Time
	hanging   int
	abandoned int
}

type host struct {
	name  string
	pages int
	srv   *httptest.Server
}

// New starts the three hosts.
func New() *Web {
	w := &Web{
		hosts: map[string]*host{}, names: map[string]string{}, quit: make(chan struct{}),
		hits: map[string]int{}, inFlight: map[string]int{}, peak: map[string]int{},
		arrivals: map[string][]time.Time{},
	}
	for _, h := range []*host{{name: "a", pages: 2000}, {name: "b", pages: 300}, {name: "c", pages: 300}} {
		h.srv = httptest.NewServer(w.handler(h))
		w.hosts[h.name] = h
		w.names[strings.TrimPrefix(h.srv.URL, "http://")] = h.name
	}
	return w
}

// Start is the page a crawl starts from: a's home page.
func (w *Web) Start() string { return w.hosts["a"].srv.URL + "/p/0" }

// Pages is how many pages exist: on host "a" alone, or on all three ("" for all).
func (w *Web) Pages(name string) int {
	if name != "" {
		return w.hosts[name].pages
	}
	return 2000 + 300 + 300 + 1 // c/hang is a page too
}

// Name turns a URL into the page's short name, such as "a/p/7".
func (w *Web) Name(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	return w.names[u.Host] + u.Path
}

// Close stops the hosts. A request still waiting on c/hang is released first, because
// an httptest server waits for its requests to finish before it closes.
func (w *Web) Close() {
	close(w.quit)
	for _, h := range w.hosts {
		h.srv.Close()
	}
}

func (w *Web) handler(h *host) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		w.begin(h.name, r.URL.Path)
		defer w.end(h.name)
		if r.URL.Path == "/hang" {
			w.hang(r)
			return
		}
		n, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/p/"))
		if err != nil || n < 0 || n >= h.pages {
			http.NotFound(rw, r)
			return
		}
		if n%10 == 9 {
			select {
			case <-time.After(25 * time.Millisecond):
			case <-r.Context().Done():
				return
			}
		}
		fmt.Fprintf(rw, "<html><title>%s/p/%d</title><body>\n", h.name, n)
		for _, l := range w.links(h, n) {
			fmt.Fprintf(rw, "<a href=%q>%s</a>\n", l, l)
		}
		fmt.Fprint(rw, "</body></html>\n")
	})
}

// links are a page's links: two children (a tree, so every page is reachable), one
// page across, home, and every 40th page one link to the next host.
func (w *Web) links(h *host, n int) []string {
	var out []string
	for _, c := range []int{2*n + 1, 2*n + 2} {
		if c < h.pages {
			out = append(out, "/p/"+strconv.Itoa(c))
		}
	}
	out = append(out, "/p/"+strconv.Itoa((n*7+3)%h.pages), "/p/0")
	if n%40 == 0 {
		switch h.name {
		case "a":
			out = append(out, w.hosts["b"].srv.URL+"/p/"+strconv.Itoa(n%300))
		case "b":
			out = append(out, w.hosts["c"].srv.URL+"/p/"+strconv.Itoa(n%300))
		case "c":
			out = append(out, w.hosts["a"].srv.URL+"/p/0")
		}
	}
	if h.name == "c" && n == 1 {
		out = append(out, "/hang")
	}
	return out
}

// hang never answers. It returns only when the client goes away (or the web closes).
func (w *Web) hang(r *http.Request) {
	w.mu.Lock()
	w.hanging++
	w.mu.Unlock()
	select {
	case <-r.Context().Done():
		w.mu.Lock()
		w.abandoned++
		w.mu.Unlock()
	case <-w.quit:
	}
	w.mu.Lock()
	w.hanging--
	w.mu.Unlock()
}

func (w *Web) begin(name, path string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.hits[name+path]++
	w.inFlight[name]++
	w.peak[name] = max(w.peak[name], w.inFlight[name])
	w.arrivals[name] = append(w.arrivals[name], time.Now())
}

func (w *Web) end(name string) {
	w.mu.Lock()
	w.inFlight[name]--
	w.mu.Unlock()
}

// Requests is how many requests all hosts have received so far.
func (w *Web) Requests() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	n := 0
	for _, c := range w.hits {
		n += c
	}
	return n
}

// Distinct is how many different pages have been requested.
func (w *Web) Distinct() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.hits)
}

// Hits is how many times one page (by short name, "a/p/0") was served.
func (w *Web) Hits(page string) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.hits[page]
}

// MostHits is the page requested most often, and how often.
func (w *Web) MostHits() (string, int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	best, n := "", 0
	for p, c := range w.hits {
		if c > n || (c == n && p < best) {
			best, n = p, c
		}
	}
	return best, n
}

// Peak is the most requests one host was handling at the same moment.
func (w *Web) Peak(name string) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.peak[name]
}

// BusiestSecond is the most requests one host received within any one second.
func (w *Web) BusiestSecond(name string) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	ts, best, lo := w.arrivals[name], 0, 0
	for hi := range ts {
		for ts[hi].Sub(ts[lo]) >= time.Second {
			lo++
		}
		best = max(best, hi-lo+1)
	}
	return best
}

// Since is how many requests arrived after t.
func (w *Web) Since(t time.Time) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	n := 0
	for _, ts := range w.arrivals {
		for _, a := range ts {
			if a.After(t) {
				n++
			}
		}
	}
	return n
}

// Hanging is how many requests are waiting on c/hang right now; Abandoned, how many
// of them ended because the client gave up.
func (w *Web) Hanging() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.hanging
}

func (w *Web) Abandoned() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.abandoned
}
