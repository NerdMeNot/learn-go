package main

import (
	"fmt"
	"io"
	"net"
	"net/http"

	"github.com/valyala/fasthttp"
)

func handler(ctx *fasthttp.RequestCtx) {
	switch string(ctx.Path()) {
	case "/hello":
		name := ctx.QueryArgs().Peek("name")
		if len(name) == 0 {
			name = []byte("stranger")
		}
		ctx.SetContentType("text/plain; charset=utf-8")
		fmt.Fprintf(ctx, "Hello, %s! You used %s.\n", name, ctx.Method())
	default:
		ctx.Error("no such page", fasthttp.StatusNotFound)
	}
}

func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	go fasthttp.Serve(ln, handler)
	base := "http://" + ln.Addr().String()

	// The server speaks plain HTTP, so the standard library's client works.
	resp, err := http.Get(base + "/hello?name=Ada")
	if err != nil {
		panic(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Println("net/http client:", resp.Status)
	fmt.Println("  Content-Type:", resp.Header.Get("Content-Type"))
	fmt.Println("  Server:      ", resp.Header.Get("Server"))
	fmt.Printf("  body:         %q\n", body)

	// And fasthttp has a client of its own.
	code, body, err := fasthttp.Get(nil, base+"/hello")
	if err != nil {
		panic(err)
	}
	fmt.Println("fasthttp client:", code)
	fmt.Printf("  body:         %q\n", body)

	code, body, err = fasthttp.Get(nil, base+"/nope")
	if err != nil {
		panic(err)
	}
	fmt.Println("fasthttp client:", code)
	fmt.Printf("  body:         %q\n", body)
}
