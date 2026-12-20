package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/valyala/fasthttp"
)

// Both servers do "work" for up to 600ms and watch for the caller leaving.
const work = 600 * time.Millisecond

func main() {
	fastDone := make(chan string, 1)
	stdDone := make(chan string, 1)

	fastLn, _ := net.Listen("tcp", "127.0.0.1:0")
	go fasthttp.Serve(fastLn, func(ctx *fasthttp.RequestCtx) {
		select {
		case <-ctx.Done():
			fastDone <- "noticed the caller left"
		case <-time.After(work):
			fastDone <- "worked the full 600ms, nobody was listening"
		}
	})

	stdLn, _ := net.Listen("tcp", "127.0.0.1:0")
	go http.Serve(stdLn, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
			stdDone <- "noticed the caller left"
		case <-time.After(work):
			stdDone <- "worked the full 600ms, nobody was listening"
		}
	}))

	// The caller gives up after 100ms.
	for _, addr := range []string{fastLn.Addr().String(), stdLn.Addr().String()} {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+"/", nil)
		_, err := http.DefaultClient.Do(req)
		cancel()
		fmt.Println("client gave up:", err != nil)
	}

	fmt.Println("fasthttp:", <-fastDone)
	fmt.Println("net/http:", <-stdDone)
}
