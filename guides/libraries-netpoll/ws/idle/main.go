package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"time"

	"github.com/cloudwego/netpoll"
)

func handle(ctx context.Context, conn netpoll.Connection) error {
	conn.Reader().Skip(conn.Reader().Len())
	return conn.Reader().Release()
}

type timerKey struct{}

// closeWhenQuiet starts a timer of our own for each new connection.
func closeWhenQuiet(conn netpoll.Connection) context.Context {
	timer := time.AfterFunc(time.Second, func() { conn.Close() })
	return context.WithValue(context.Background(), timerKey{}, timer)
}

// handleAndReset winds that timer back every time bytes arrive.
func handleAndReset(ctx context.Context, conn netpoll.Connection) error {
	ctx.Value(timerKey{}).(*time.Timer).Reset(time.Second)
	return handle(ctx, conn)
}

func try(name, addr string, onRequest netpoll.OnRequest, opts ...netpoll.Option) {
	listener, err := netpoll.CreateListener("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	loop, err := netpoll.NewEventLoop(onRequest, opts...)
	if err != nil {
		log.Fatal(err)
	}
	go loop.Serve(listener)

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	// Send nothing. See if the server hangs up within three seconds.
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, err = conn.Read(make([]byte, 1))
	if errors.Is(err, io.EOF) {
		fmt.Println(name, "server closed the connection")
	} else {
		fmt.Println(name, "still open after 3s")
	}
}

func main() {
	try("idle and read timeouts, 1s:", "127.0.0.1:8081", handle,
		netpoll.WithIdleTimeout(time.Second),
		netpoll.WithReadTimeout(time.Second))
	try("our own timer, 1s:         ", "127.0.0.1:8082", handleAndReset,
		netpoll.WithOnPrepare(closeWhenQuiet))
}
