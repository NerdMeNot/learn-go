package main

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/quic-go/quic-go"

	"example.com/lab/selfsigned"
)

func main() {
	serverTLS, clientTLS := selfsigned.New("lazy")

	ln, err := quic.ListenAddr("127.0.0.1:0", serverTLS, nil)
	if err != nil {
		panic(err)
	}
	defer ln.Close()

	gaveUp := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := ln.Accept(context.Background())
		if err != nil {
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_, err = conn.AcceptStream(ctx)
		fmt.Println("server, first wait: ", err)
		close(gaveUp)

		stream, err := conn.AcceptStream(context.Background())
		if err != nil {
			return
		}
		text, _ := io.ReadAll(stream)
		fmt.Printf("server, second wait: accepted a stream carrying %q\n", text)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := quic.DialAddr(ctx, ln.Addr().String(), clientTLS, nil)
	if err != nil {
		panic(err)
	}
	defer conn.CloseWithError(0, "")

	stream, err := conn.OpenStream()
	if err != nil {
		panic(err)
	}
	fmt.Println("client: opened stream", stream.StreamID(), "and wrote nothing")

	<-gaveUp
	fmt.Println("client: now writing")
	stream.Write([]byte("hello"))
	stream.Close()
	<-done
}
