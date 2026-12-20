package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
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
	log.Printf("rate limit: %d/min per caller, burst %d, idle TTL %s, max keys %d", ratePerMinute, burst, idleTTL, maxKeys)
	return limit(newLimiter(ratePerMinute, burst, idleTTL, maxKeys, time.Now, log.Printf), newApp())
}

func newApp() http.Handler {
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
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, newServer()))
}
