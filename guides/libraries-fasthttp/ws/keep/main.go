package main

import (
	"fmt"
	"net"
	"strings"

	"github.com/valyala/fasthttp"
)

// Two ways to remember who visited. The first keeps what Peek returned.
// The second copies it into a string first.
var (
	keptBytes   [][]byte
	keptStrings []string
)

func handler(ctx *fasthttp.RequestCtx) {
	name := ctx.QueryArgs().Peek("name")
	keptBytes = append(keptBytes, name)
	keptStrings = append(keptStrings, string(name))
	fmt.Fprintf(ctx, "hi %s", name)
}

func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	go fasthttp.Serve(ln, handler)
	base := "http://" + ln.Addr().String()

	// Three visitors, one after another, on the same connection.
	c := &fasthttp.HostClient{Addr: ln.Addr().String()}
	for _, who := range []string{"ada", "bob", "cyd"} {
		code, _, err := c.Get(nil, base+"/?name="+who)
		if err != nil || code != 200 {
			panic(fmt.Sprint(code, err))
		}
	}

	var parts []string
	for _, b := range keptBytes {
		parts = append(parts, string(b))
	}
	fmt.Println("kept the []byte:", strings.Join(parts, " "))
	fmt.Println("kept a string:  ", strings.Join(keptStrings, " "))
}
