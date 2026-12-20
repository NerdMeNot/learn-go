package main

import (
	"context"
	"fmt"
	"time"

	"github.com/quic-go/quic-go"

	"example.com/lab/selfsigned"
)

func main() {
	serverTLS, clientTLS := selfsigned.New("chat")

	ln, err := quic.ListenAddr("127.0.0.1:0", serverTLS, nil)
	if err != nil {
		panic(err)
	}
	defer ln.Close()
	go func() {
		for {
			if _, err := ln.Accept(context.Background()); err != nil {
				return
			}
		}
	}()

	try := func(name string, protos []string) {
		conf := clientTLS.Clone()
		conf.NextProtos = protos
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		conn, err := quic.DialAddr(ctx, ln.Addr().String(), conf, nil)
		if err != nil {
			fmt.Printf("%-18s %v\n", name+":", err)
			return
		}
		fmt.Printf("%-18s connected, speaking %q\n", name+":", conn.ConnectionState().TLS.NegotiatedProtocol)
		conn.CloseWithError(0, "")
	}

	try("no NextProtos", nil)
	try("wrong NextProtos", []string{"chat-v2"})
	try("matching", []string{"chat"})
}
