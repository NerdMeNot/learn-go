package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"net/http"
	"time"
)

func main() {
	stopStreams := make(chan struct{})
	srv := &http.Server{}
	srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A stream (server-sent events, a long poll): it never ends by itself.
		t := time.NewTicker(10 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				fmt.Fprintln(w, "data: tick")
				w.(http.Flusher).Flush()
			case <-stopStreams:
				fmt.Fprintln(w, "data: server going away")
				return
			case <-r.Context().Done():
				return
			}
		}
	})
	// Shutdown calls this when it starts. It must not wait for anything.
	srv.RegisterOnShutdown(func() { close(stopStreams) })

	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	go srv.Serve(ln)

	resp, err := http.Get("http://" + ln.Addr().String())
	if err != nil {
		fmt.Println(err)
		return
	}
	lines := bufio.NewScanner(resp.Body)
	lines.Scan()
	fmt.Println("client:", lines.Text())

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	start := time.Now()
	shutdown := make(chan error, 1)
	go func() { shutdown <- srv.Shutdown(ctx) }()

	last := ""
	for lines.Scan() {
		last = lines.Text()
	}
	fmt.Println("client's last line:", last)
	fmt.Println("Shutdown:", <-shutdown, "- in well under the 2s budget:", time.Since(start) < time.Second)
}
