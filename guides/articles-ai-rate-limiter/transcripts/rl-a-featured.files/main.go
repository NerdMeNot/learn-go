package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
)

// Item is one thing in the store.
type Item struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// store keeps items in memory.
type store struct {
	mu     sync.Mutex
	items  []Item
	nextID int
}

func (s *store) list() []Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Item(nil), s.items...)
}

func (s *store) add(name string) Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	it := Item{ID: s.nextID, Name: name}
	s.items = append(s.items, it)
	return it
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func newServer() http.Handler {
	st := &store{}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /items", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, st.list())
	})
	mux.HandleFunc("POST /items", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Name string }
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Name == "" {
			http.Error(w, "name is required", http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusCreated, st.add(in.Name))
	})
	return mux
}

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	rate := envFloat("RATE_LIMIT_RPS", 10)
	burst := int(envFloat("RATE_LIMIT_BURST", 20))
	rl := newRateLimiter(rate, burst)
	trusted, err := parseTrustedProxies(os.Getenv("TRUSTED_PROXIES"))
	if err != nil {
		log.Fatal(err)
	}
	rl.trusted = trusted
	handler := rl.middleware(newServer(), "/healthz")

	log.Printf("listening on %s (rate limit %.1f req/s, burst %d per IP)", addr, rate, burst)
	log.Fatal(http.ListenAndServe(addr, handler))
}

// envFloat reads a positive float from the environment, or returns def.
func envFloat(key string, def float64) float64 {
	if v, err := strconv.ParseFloat(os.Getenv(key), 64); err == nil && v > 0 {
		return v
	}
	return def
}
