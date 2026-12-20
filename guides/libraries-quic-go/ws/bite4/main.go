package main

import (
	"context"
	"crypto/tls"
	"fmt"

	"github.com/quic-go/quic-go"
)

// The shape of a lot of older quic-go code and tutorials.
func dial(addr string) (quic.Connection, error) {
	return quic.DialAddr(context.Background(), addr, &tls.Config{NextProtos: []string{"demo"}}, nil)
}

func main() {
	conn, err := dial("localhost:4242")
	fmt.Println(conn, err)
}
