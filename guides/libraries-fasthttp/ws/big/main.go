package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"

	"github.com/valyala/fasthttp"
)

func main() {
	fastLn, _ := net.Listen("tcp", "127.0.0.1:0")
	server := &fasthttp.Server{
		Handler: func(ctx *fasthttp.RequestCtx) {
			fmt.Fprintf(ctx, "got %d bytes", len(ctx.PostBody()))
		},
		Logger: log.New(io.Discard, "", 0), // it logs the refused body; keep the output readable
	}
	go server.Serve(fastLn)

	stdLn, _ := net.Listen("tcp", "127.0.0.1:0")
	go http.Serve(stdLn, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, _ := io.Copy(io.Discard, r.Body)
		fmt.Fprintf(w, "got %d bytes", n)
	}))

	for _, mb := range []int{1, 4, 5} {
		payload := bytes.Repeat([]byte("x"), mb<<20)
		for _, s := range []struct{ name, addr string }{
			{"fasthttp", fastLn.Addr().String()},
			{"net/http", stdLn.Addr().String()},
		} {
			resp, err := http.Post("http://"+s.addr, "text/plain", bytes.NewReader(payload))
			if err != nil {
				fmt.Printf("%d MB to %s: %v\n", mb, s.name, err)
				continue
			}
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			fmt.Printf("%d MB to %s: %s, %q\n", mb, s.name, resp.Status, body)
		}
	}
}
