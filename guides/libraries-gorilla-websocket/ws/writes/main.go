package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"

	"github.com/gorilla/websocket"
)

const (
	writers  = 4
	messages = 2000
)

var upgrader = websocket.Upgrader{}

// handler starts several goroutines that all push to the same connection. With
// lock set, they take a mutex around every write.
func handler(lock bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()

		var mu, seenMu sync.Mutex
		seen := map[string]bool{}
		var wg sync.WaitGroup
		for range writers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() {
					if p := recover(); p != nil {
						seenMu.Lock()
						seen[fmt.Sprint(p)] = true
						seenMu.Unlock()
					}
				}()
				for range messages {
					if lock {
						mu.Lock()
					}
					err := conn.WriteMessage(websocket.TextMessage, []byte("tick"))
					if lock {
						mu.Unlock()
					}
					if err != nil {
						return
					}
				}
			}()
		}
		wg.Wait()

		if len(seen) == 0 {
			fmt.Println("server: no goroutine panicked")
		}
		for p := range seen {
			fmt.Printf("server: a goroutine panicked: %s\n", p)
		}
	}
}

func run(lock bool) {
	srv := httptest.NewServer(handler(lock))
	defer srv.Close()

	url := "ws" + strings.TrimPrefix(srv.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		fmt.Println("dial:", err)
		return
	}
	defer conn.Close()
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}

func main() {
	fmt.Println("four goroutines, one connection, no lock:")
	run(false)
	fmt.Println("same, with a mutex around each write:")
	run(true)
}
