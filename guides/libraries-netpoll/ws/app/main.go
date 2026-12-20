package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net"
	"runtime"
	"time"

	"github.com/cloudwego/netpoll"
)

// greet runs when a connection has bytes waiting.
func greet(ctx context.Context, conn netpoll.Connection) error {
	line, err := conn.Reader().Until('\n') // waits for the whole line
	if err != nil {
		return conn.Close()
	}
	conn.Writer().WriteString("hello, " + string(line))
	conn.Reader().Release() // done with line, netpoll may reuse it
	return conn.Writer().Flush()
}

func main() {
	listener, err := netpoll.CreateListener("tcp", "127.0.0.1:8080")
	if err != nil {
		log.Fatal(err)
	}
	loop, err := netpoll.NewEventLoop(greet, netpoll.WithReadTimeout(time.Second))
	if err != nil {
		log.Fatal(err)
	}
	go loop.Serve(listener)

	// The client is plain net. It's ordinary TCP on the wire.
	conn := dial()
	fmt.Fprintln(conn, "gopher")
	reply, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(reply)

	quiet := make([]net.Conn, 1000)
	for i := range quiet {
		quiet[i] = dial()
	}
	time.Sleep(500 * time.Millisecond)
	fmt.Println("1000 quiet connections, goroutines:", runtime.NumGoroutine())

	for _, c := range append(quiet, conn) {
		c.Close()
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	fmt.Println("shutdown:", loop.Shutdown(ctx))
}

func dial() net.Conn {
	conn, err := net.Dial("tcp", "127.0.0.1:8080")
	if err != nil {
		log.Fatal(err)
	}
	return conn
}
