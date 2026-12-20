package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/quic-go/quic-go"

	"example.com/lab/selfsigned"
)

func main() {
	serverTLS, clientTLS := selfsigned.New("datagrams")
	conf := &quic.Config{EnableDatagrams: true} // both sides must ask for it

	ln, err := quic.ListenAddr("127.0.0.1:0", serverTLS, conf)
	if err != nil {
		panic(err)
	}
	defer ln.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	go func() {
		conn, err := ln.Accept(ctx)
		if err != nil {
			return
		}
		for {
			msg, err := conn.ReceiveDatagram(ctx)
			if err != nil {
				return
			}
			fmt.Printf("server got a datagram: %q\n", msg)
		}
	}()

	conn, err := quic.DialAddr(ctx, ln.Addr().String(), clientTLS, conf)
	if err != nil {
		panic(err)
	}
	defer conn.CloseWithError(0, "bye")

	state := conn.ConnectionState()
	fmt.Println("peer supports datagrams:", state.SupportsDatagrams.Remote)

	if err := conn.SendDatagram([]byte("position 10,20")); err != nil {
		panic(err)
	}
	time.Sleep(200 * time.Millisecond) // datagrams are never retransmitted, so give this one time to land

	err = conn.SendDatagram(make([]byte, 5000))
	var tooLarge *quic.DatagramTooLargeError
	if errors.As(err, &tooLarge) {
		fmt.Println("5000 bytes: too large, the limit right now is", tooLarge.MaxDatagramPayloadSize)
	}
}
