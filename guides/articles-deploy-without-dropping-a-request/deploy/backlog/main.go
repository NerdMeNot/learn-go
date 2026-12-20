// backlog asks one question: if connections are already waiting for v1 to accept them
// when v1 closes its listener, what happens to them?
//
//	go run ./backlog          v1 and v2 each open their own socket, with SO_REUSEPORT
//	go run ./backlog -shared  v1 opens a socket, and v2 gets a copy of it
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

const addr = "127.0.0.1:8080"

func twoSockets() (v1, v2 net.Listener) {
	lc := net.ListenConfig{
		Control: func(network, address string, c syscall.RawConn) error {
			var err error
			c.Control(func(fd uintptr) {
				err = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_REUSEPORT, 1)
			})
			return err
		},
	}
	v1, err := lc.Listen(context.Background(), "tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	v2, err = lc.Listen(context.Background(), "tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("v1 and v2 each have their own socket on port 8080")
	return v1, v2
}

func oneSocket() (v1, v2 net.Listener) {
	v1, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	copied, err := v1.(*net.TCPListener).File()
	if err != nil {
		log.Fatal(err)
	}
	v2, err = net.FileListener(copied)
	if err != nil {
		log.Fatal(err)
	}
	copied.Close()
	fmt.Println("v1 has a socket on port 8080, and v2 has a copy of that same socket")
	return v1, v2
}

func main() {
	shared := flag.Bool("shared", false, "give v2 a copy of v1's socket")
	flag.Parse()

	var v1, v2 net.Listener
	if *shared {
		v1, v2 = oneSocket()
	} else {
		v1, v2 = twoSockets()
	}

	// A hundred clients connect. The kernel says yes to each of them and puts
	// them in a queue. Nobody has called Accept yet.
	var clients []net.Conn
	for range 100 {
		c, err := net.Dial("tcp", addr)
		if err != nil {
			log.Fatal(err)
		}
		clients = append(clients, c)
	}
	fmt.Println("100 clients have connected. nobody has called Accept yet")
	time.Sleep(500 * time.Millisecond)

	v1.Close()
	fmt.Println("v1 closes its listener")

	// v2 accepts everybody it can find, and says hello.
	go func() {
		for {
			c, err := v2.Accept()
			if err != nil {
				return
			}
			fmt.Fprintln(c, "hello")
			c.Close()
		}
	}()

	answered, reset := 0, 0
	for _, c := range clients {
		c.SetReadDeadline(time.Now().Add(5 * time.Second))
		_, err := bufio.NewReader(c).ReadString('\n')
		switch {
		case err == nil:
			answered++
		case errors.Is(err, syscall.ECONNRESET):
			reset++
		default:
			fmt.Println(err)
		}
		c.Close()
	}
	fmt.Printf("\n%3d answered by v2\n%3d connection reset by peer\n", answered, reset)
}
