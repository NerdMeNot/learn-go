package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// hub is the part the library leaves to you: who is connected right now.
type hub struct {
	mu    sync.Mutex
	conns map[*websocket.Conn]struct{}
}

func (h *hub) add(c *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.conns[c] = struct{}{}
}

func (h *hub) remove(c *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.conns, c)
}

func (h *hub) count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.conns)
}

func (h *hub) publish(msg string) {
	h.mu.Lock()
	conns := make([]*websocket.Conn, 0, len(h.conns))
	for c := range h.conns {
		conns = append(conns, c)
	}
	h.mu.Unlock()

	for _, c := range conns {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		err := wsjson.Write(ctx, c, msg)
		cancel()
		if err != nil {
			h.remove(c)
			c.CloseNow()
		}
	}
}

func (h *hub) serve(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer c.CloseNow()

	h.add(c)
	defer h.remove(c)
	<-c.CloseRead(context.Background()).Done()
}

func waitFor(n int, h *hub) {
	for h.count() != n {
		time.Sleep(5 * time.Millisecond)
	}
}

func main() {
	h := &hub{conns: map[*websocket.Conn]struct{}{}}
	srv := httptest.NewServer(http.HandlerFunc(h.serve))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Three pages connect. Page c only stays for two updates.
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		seen []string
	)
	for _, p := range []struct {
		name string
		want int
	}{{"a", 3}, {"b", 3}, {"c", 2}} {
		c, _, err := websocket.Dial(ctx, srv.URL, nil)
		if err != nil {
			panic(err)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer c.CloseNow()
			var got []string
			for range p.want {
				var msg string
				if err := wsjson.Read(ctx, c, &msg); err != nil {
					panic(err)
				}
				got = append(got, msg)
			}
			c.Close(websocket.StatusNormalClosure, "")
			mu.Lock()
			seen = append(seen, fmt.Sprintf("page %s got: %s", p.name, strings.Join(got, ", ")))
			mu.Unlock()
		}()
	}
	waitFor(3, h)
	fmt.Println("connected:", h.count())

	h.publish("build started")
	h.publish("build passed")
	waitFor(2, h) // page c has read two updates and left
	fmt.Println("connected:", h.count())
	h.publish("deployed")

	wg.Wait()
	slices.Sort(seen)
	for _, s := range seen {
		fmt.Println(s)
	}
}
