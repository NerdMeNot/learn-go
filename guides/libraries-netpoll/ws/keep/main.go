package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/cloudwego/netpoll"
)

var (
	kept   []byte // the slice Next gave us
	copied string // the copy ReadString gave us
	done   = make(chan struct{})
)

func remember(ctx context.Context, conn netpoll.Connection) error {
	r := conn.Reader()
	if kept == nil {
		kept, _ = r.Next(5)
		copied, _ = r.ReadString(5)
		fmt.Printf("first message:  Next gave %q, ReadString gave %q\n",
			kept, copied)
		return r.Release()
	}
	data, _ := r.Next(r.Len()) // later traffic, read and thrown away
	last := bytes.HasSuffix(data, []byte("."))
	r.Release()
	if last {
		close(done)
	}
	return nil
}

func main() {
	listener, err := netpoll.CreateListener("tcp", "127.0.0.1:8080")
	if err != nil {
		log.Fatal(err)
	}
	loop, err := netpoll.NewEventLoop(remember)
	if err != nil {
		log.Fatal(err)
	}
	go loop.Serve(listener)

	alice := dial()
	send(alice, []byte("alicealice"))
	for range 10 { // 10 KB more, enough to move on to a new buffer
		send(alice, bytes.Repeat([]byte("z"), 1000))
	}

	bobby := dial() // someone else entirely
	send(bobby, []byte("bobby."))
	<-done

	fmt.Printf("after Release:  Next's slice says %q, the copy says %q\n",
		kept, copied)
}

func dial() net.Conn {
	conn, err := net.Dial("tcp", "127.0.0.1:8080")
	if err != nil {
		log.Fatal(err)
	}
	return conn
}

func send(conn net.Conn, p []byte) {
	if _, err := conn.Write(p); err != nil {
		log.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
}
