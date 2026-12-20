// Command mailserver is a fake email provider's HTTP API, for counting what
// really arrives. POST /send delivers one message to an inbox in memory; the
// other endpoints report on what it has seen.
//
// Like a real provider it takes an optional Idempotency-Key header: a second
// request with a key it has already delivered is answered but not delivered
// again. Its flags make it slow (-ack-delay: deliver at once, answer later),
// flaky (-flaky: refuse a share of requests with 503 before delivering), and
// anything sent to @bounce.example is refused with 500, every time.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type server struct {
	ackDelay time.Duration
	flaky    float64

	mu        sync.Mutex
	requests  int            // every POST /send
	delivered int            // messages put in an inbox
	deduped   int            // requests answered from an idempotency key
	refused   int            // 500s and 503s
	inbox     map[string]int // address -> messages delivered
	keys      map[string]bool
}

func main() {
	addr := flag.String("addr", "localhost:4025", "address to listen on")
	ackDelay := flag.Duration("ack-delay", 0, "how long to wait before answering a delivered message")
	flaky := flag.Float64("flaky", 0, "share of requests refused with 503 (0 to 1)")
	flag.Parse()
	log.SetFlags(0)

	s := &server{ackDelay: *ackDelay, flaky: *flaky, inbox: map[string]int{}, keys: map[string]bool{}}
	http.HandleFunc("POST /send", s.send)
	http.HandleFunc("GET /stats", s.stats)
	http.HandleFunc("GET /inbox", s.inboxCount)
	http.HandleFunc("GET /wait", s.wait)
	log.Printf("mailserver listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}

func (s *server) send(w http.ResponseWriter, r *http.Request) {
	var msg struct{ To, Subject string }
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil || msg.To == "" {
		http.Error(w, "bad message", http.StatusBadRequest)
		return
	}
	key := r.Header.Get("Idempotency-Key")

	s.mu.Lock()
	s.requests++
	switch {
	case strings.HasSuffix(msg.To, "@bounce.example"):
		s.refused++
		s.mu.Unlock()
		http.Error(w, "mailbox unavailable", http.StatusInternalServerError)
		return
	case rand.Float64() < s.flaky:
		s.refused++
		s.mu.Unlock()
		http.Error(w, "try again later", http.StatusServiceUnavailable)
		return
	case key != "" && s.keys[key]:
		s.deduped++
		s.mu.Unlock()
		fmt.Fprintln(w, `{"status":"already sent"}`)
		return
	}
	if key != "" {
		s.keys[key] = true
	}
	s.inbox[msg.To]++
	s.delivered++
	s.mu.Unlock()

	// The message is in the inbox now. A slow provider takes its time to say so.
	time.Sleep(s.ackDelay)
	fmt.Fprintln(w, `{"status":"sent"}`)
}

func (s *server) stats(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	twice := 0
	for _, n := range s.inbox {
		if n > 1 {
			twice++
		}
	}
	fmt.Fprintf(w, "requests: %d\ndelivered: %d\nrefused: %d\ndeduplicated: %d\n", s.requests, s.delivered, s.refused, s.deduped)
	fmt.Fprintf(w, "inboxes with mail: %d\ninboxes with more than one: %d\n", len(s.inbox), twice)
}

func (s *server) inboxCount(w http.ResponseWriter, r *http.Request) {
	to := r.URL.Query().Get("to")
	s.mu.Lock()
	defer s.mu.Unlock()
	fmt.Fprintf(w, "%s has %d email(s)\n", to, s.inbox[to])
}

// wait answers once the server has seen ?requests=N requests or delivered
// ?delivered=N messages, so a script can act at an exact moment.
func (s *server) wait(w http.ResponseWriter, r *http.Request) {
	field := "requests"
	n, err := strconv.Atoi(r.URL.Query().Get(field))
	if err != nil {
		field = "delivered"
		n, err = strconv.Atoi(r.URL.Query().Get(field))
	}
	if err != nil {
		http.Error(w, "want ?requests=N or ?delivered=N", http.StatusBadRequest)
		return
	}
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		s.mu.Lock()
		got := s.requests
		if field == "delivered" {
			got = s.delivered
		}
		s.mu.Unlock()
		if got >= n {
			fmt.Fprintf(w, "%s: %d\n", field, got)
			return
		}
	}
	http.Error(w, "timed out", http.StatusGatewayTimeout)
}
