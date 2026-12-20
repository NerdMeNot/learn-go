package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/quic-go/quic-go"

	"example.com/lab/selfsigned"
)

func main() {
	serverTLS, clientTLS := selfsigned.New("shout")

	ln, err := quic.ListenAddr("127.0.0.1:0", serverTLS, nil)
	if err != nil {
		panic(err)
	}
	defer ln.Close()

	// The server: for every stream a client opens, read it to the end and
	// send it back in capitals.
	go func() {
		conn, err := ln.Accept(context.Background())
		if err != nil {
			return
		}
		for {
			stream, err := conn.AcceptStream(context.Background())
			if err != nil {
				return
			}
			go func() {
				text, _ := io.ReadAll(stream)
				stream.Write([]byte(strings.ToUpper(string(text))))
				stream.Close()
			}()
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := quic.DialAddr(ctx, ln.Addr().String(), clientTLS, nil)
	if err != nil {
		panic(err)
	}
	defer conn.CloseWithError(0, "bye")

	// One connection, three streams at the same time.
	messages := []string{"one connection", "three streams", "no head-of-line queue"}
	replies := make([]string, len(messages))
	var wg sync.WaitGroup
	for i, msg := range messages {
		wg.Add(1)
		go func() {
			defer wg.Done()
			stream, err := conn.OpenStreamSync(ctx)
			if err != nil {
				panic(err)
			}
			stream.Write([]byte(msg))
			stream.Close() // we are done sending; the server's ReadAll can finish
			reply, _ := io.ReadAll(stream)
			replies[i] = string(reply)
		}()
	}
	wg.Wait()
	for i, reply := range replies {
		fmt.Printf("stream %d: %q -> %q\n", i, messages[i], reply)
	}

	state := conn.ConnectionState()
	fmt.Println("QUIC version:", state.Version)
	fmt.Println("TLS version: ", tls.VersionName(state.TLS.Version))
	fmt.Println("ALPN:        ", state.TLS.NegotiatedProtocol)
}
