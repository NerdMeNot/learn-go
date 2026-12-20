// Two clients, one event loop, and a worker goroutine that answers a little later.
package main

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"time"

	"example.com/gnetdemo/quiet"
	"github.com/panjf2000/gnet/v2"
)

type server struct {
	gnet.BuiltinEventEngine
	ready chan gnet.Engine
	copy  bool
}

func (s *server) OnBoot(eng gnet.Engine) gnet.Action { s.ready <- eng; return gnet.None }

func (s *server) OnTraffic(c gnet.Conn) gnet.Action {
	buf, _ := c.Next(-1)
	if s.copy {
		buf = bytes.Clone(buf)
	}
	go func() {
		time.Sleep(200 * time.Millisecond) // pretend to do some work
		c.AsyncWrite(buf, nil)
	}()
	return gnet.None
}

func exchange(addr, msg string, wait time.Duration) string {
	time.Sleep(wait)
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	conn.Write([]byte(msg))
	reply := make([]byte, 32)
	n, _ := conn.Read(reply)
	return string(reply[:n])
}

func trial(name string, s *server, addr string) {
	s.ready = make(chan gnet.Engine, 1)
	go gnet.Run(s, "tcp://"+addr, gnet.WithNumEventLoop(1), gnet.WithLogger(quiet.Logger))
	eng := <-s.ready

	first := make(chan string, 1)
	go func() { first <- exchange(addr, "alice's data", 0) }()
	bob := exchange(addr, "bobby's data", 50*time.Millisecond)
	fmt.Printf("%-18s alice got %q, bob got %q\n", name, <-first, bob)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	eng.Stop(ctx)
}

func main() {
	trial("buf used later:", &server{}, "127.0.0.1:9005")
	trial("buf copied first:", &server{copy: true}, "127.0.0.1:9006")
}
