package main

import (
	"context"
	"fmt"
	"time"

	"github.com/quic-go/quic-go"

	"example.com/lab/selfsigned"
)

func main() {
	serverTLS, clientTLS := selfsigned.New("idle")

	// 500 ms is far shorter than you would use. It just keeps this demo quick.
	run := func(name string, keepAlive time.Duration) {
		conf := &quic.Config{MaxIdleTimeout: 500 * time.Millisecond, KeepAlivePeriod: keepAlive}

		ln, err := quic.ListenAddr("127.0.0.1:0", serverTLS, conf)
		if err != nil {
			panic(err)
		}
		defer ln.Close()
		go ln.Accept(context.Background())

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		conn, err := quic.DialAddr(ctx, ln.Addr().String(), clientTLS, conf)
		if err != nil {
			panic(err)
		}
		defer conn.CloseWithError(0, "")

		time.Sleep(1500 * time.Millisecond) // three times the idle timeout, with nothing to say

		_, err = conn.OpenStream()
		if err != nil {
			fmt.Printf("%-20s OpenStream after 1.5s: %v\n", name, err)
			return
		}
		fmt.Printf("%-20s OpenStream after 1.5s: fine\n", name)
	}

	run("no keep-alive:", 0)
	run("KeepAlivePeriod 100ms:", 100*time.Millisecond)
}
