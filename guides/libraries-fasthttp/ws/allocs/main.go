package main

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"runtime"
	"time"

	"github.com/valyala/fasthttp"
)

const requests = 50000

var (
	request = []byte("GET /hello HTTP/1.1\r\nHost: example.com\r\n\r\n")
	want    = []byte("Hello, world!")
)

// measure sends requests one at a time down a single connection and reports
// how many allocations and how much time each took, client and server together.
func measure(name, addr string) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	buf := make([]byte, 4096)

	roundTrip := func() {
		if _, err := conn.Write(request); err != nil {
			panic(err)
		}
		got := 0
		for !bytes.HasSuffix(buf[:got], want) {
			n, err := conn.Read(buf[got:])
			if err != nil {
				panic(err)
			}
			got += n
		}
	}

	for range 1000 { // warm up
		roundTrip()
	}
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	for range requests {
		roundTrip()
	}
	elapsed := time.Since(start)
	runtime.ReadMemStats(&after)

	fmt.Printf("%-9s %5.1f allocations and %6.0f bytes per request, %5.1f µs per request\n",
		name,
		float64(after.Mallocs-before.Mallocs)/requests,
		float64(after.TotalAlloc-before.TotalAlloc)/requests,
		float64(elapsed.Microseconds())/requests)
}

func main() {
	fastLn, _ := net.Listen("tcp", "127.0.0.1:0")
	go fasthttp.Serve(fastLn, func(ctx *fasthttp.RequestCtx) {
		ctx.SetBodyString("Hello, world!")
	})

	stdLn, _ := net.Listen("tcp", "127.0.0.1:0")
	go http.Serve(stdLn, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "Hello, world!")
	}))

	fmt.Printf("%d requests each, one connection, GOMAXPROCS=%d\n", requests, runtime.GOMAXPROCS(0))
	measure("fasthttp", fastLn.Addr().String())
	measure("net/http", stdLn.Addr().String())
}
