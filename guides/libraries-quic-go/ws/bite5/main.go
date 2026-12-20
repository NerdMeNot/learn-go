package main

import (
	"context"
	"fmt"
	"time"

	"github.com/quic-go/quic-go"

	"example.com/lab/selfsigned"
)

func main() {
	serverTLS, clientTLS := selfsigned.New("datagrams")

	// The server forgot EnableDatagrams. The client did not.
	ln, err := quic.ListenAddr("127.0.0.1:0", serverTLS, nil)
	if err != nil {
		panic(err)
	}
	defer ln.Close()
	go ln.Accept(context.Background())

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := quic.DialAddr(ctx, ln.Addr().String(), clientTLS, &quic.Config{EnableDatagrams: true})
	if err != nil {
		panic(err)
	}
	defer conn.CloseWithError(0, "")

	fmt.Println("peer supports datagrams:", conn.ConnectionState().SupportsDatagrams.Remote)
	fmt.Println("SendDatagram:", conn.SendDatagram([]byte("ping")))
}
