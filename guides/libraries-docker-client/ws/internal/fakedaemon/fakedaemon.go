// Package fakedaemon is a stand-in for the Docker daemon: a small HTTP server
// that answers only the requests the programs on the page make. It is not
// Docker, and nothing it says is evidence about what a real daemon does.
package fakedaemon

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sync"
)

// Daemon is a fake Engine API server.
type Daemon struct {
	srv  *httptest.Server
	mu   sync.Mutex
	seen []string
}

var versionPrefix = regexp.MustCompile(`^/v[0-9]+\.[0-9]+`)

// New starts a fake daemon that reports apiVersion in its ping answer. routes
// maps "METHOD /path" (without the /v1.xx prefix) to a handler.
func New(apiVersion string, routes map[string]http.HandlerFunc) *Daemon {
	d := &Daemon{}
	d.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d.mu.Lock()
		d.seen = append(d.seen, r.Method+" "+r.URL.RequestURI())
		d.mu.Unlock()

		if r.URL.Path == "/_ping" {
			w.Header().Set("Api-Version", apiVersion)
			w.Header().Set("Ostype", "linux")
			if r.Method == http.MethodGet {
				fmt.Fprint(w, "OK")
			}
			return
		}
		path := versionPrefix.ReplaceAllString(r.URL.Path, "")
		if h, ok := routes[r.Method+" "+path]; ok {
			h(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"message":"page not found"}`)
	}))
	return d
}

// Host is the address to give to client.WithHost.
func (d *Daemon) Host() string { return "tcp://" + d.srv.Listener.Addr().String() }

// Seen lists the requests the daemon has received, in order.
func (d *Daemon) Seen() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]string(nil), d.seen...)
}

// Close stops the server.
func (d *Daemon) Close() { d.srv.Close() }
