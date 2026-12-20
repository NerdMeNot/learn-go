package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync/atomic"
	"time"

	"github.com/cloudwego/netpoll"
)

const size = 10 // every message is ten bytes

var calls atomic.Int64

// returnEarly says "not all here yet, call me when there's more".
func returnEarly(ctx context.Context, conn netpoll.Connection) error {
	calls.Add(1)
	if conn.Reader().Len() < size {
		return nil
	}
	return consume(conn)
}

// justAsk asks for ten bytes and waits until it has them.
func justAsk(ctx context.Context, conn netpoll.Connection) error {
	calls.Add(1)
	return consume(conn)
}

func consume(conn netpoll.Connection) error {
	if _, err := conn.Reader().Next(size); err != nil {
		return conn.Close()
	}
	return conn.Reader().Release()
}

func try(name, addr string, onRequest netpoll.OnRequest) {
	listener, err := netpoll.CreateListener("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	loop, err := netpoll.NewEventLoop(onRequest)
	if err != nil {
		log.Fatal(err)
	}
	go loop.Serve(listener)

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	calls.Store(0)
	conn.Write([]byte("half")) // 4 of the 10 bytes
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("%s half sent, handler calls: %d\n", name, calls.Load())

	conn.Close() // the client gives up
	time.Sleep(200 * time.Millisecond)
	calls.Store(0)
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("%s client gone, calls since: %d\n", name, calls.Load())
}

func main() {
	try("justAsk:    ", "127.0.0.1:8081", justAsk)
	try("returnEarly:", "127.0.0.1:8082", returnEarly)
}
