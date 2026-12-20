// blackhole: a "package proxy" that answers nothing. It accepts connections, reads the
// request and then says nothing, ever.
package main

import (
	"fmt"
	"io"
	"net"
)

func main() {
	l, err := net.Listen("tcp", "127.0.0.1:8099")
	if err != nil {
		panic(err)
	}
	fmt.Println("blackhole listening on", l.Addr())
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		go io.Copy(io.Discard, c)
	}
}
