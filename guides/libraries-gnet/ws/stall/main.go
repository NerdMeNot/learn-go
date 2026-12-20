// One slow request, one quick request on another connection. Who waits for whom?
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
	async bool
}

func (s *server) OnBoot(eng gnet.Engine) gnet.Action { s.ready <- eng; return gnet.None }

func (s *server) OnTraffic(c gnet.Conn) gnet.Action {
	buf, _ := c.Next(-1)
	msg := bytes.Clone(buf) // our own copy: more on why in the next example
	if !s.async {
		if string(msg) == "slow" {
			time.Sleep(500 * time.Millisecond) // "calling the database"
		}
		c.Write(msg)
		return gnet.None
	}
	go func() {
		if string(msg) == "slow" {
			time.Sleep(500 * time.Millisecond)
		}
		c.AsyncWrite(msg, nil)
	}()
	return gnet.None
}

func ask(addr, msg string) time.Duration {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	start := time.Now()
	conn.Write([]byte(msg))
	reply := make([]byte, 16)
	conn.Read(reply)
	return time.Since(start)
}

func trial(name string, s *server, addr string) {
	s.ready = make(chan gnet.Engine, 1)
	// One event loop, which is also gnet's default when you don't ask for more.
	go gnet.Run(s, "tcp://"+addr, gnet.WithNumEventLoop(1), gnet.WithLogger(quiet.Logger))
	eng := <-s.ready

	slow := make(chan time.Duration, 1)
	go func() { slow <- ask(addr, "slow") }()
	time.Sleep(100 * time.Millisecond) // let "slow" arrive first
	quick := ask(addr, "quick")
	fmt.Printf("%-22s quick request took %v, slow request took %v\n",
		name, quick.Round(100*time.Millisecond), (<-slow).Round(100*time.Millisecond))

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	eng.Stop(ctx)
}

func main() {
	trial("sleeping in OnTraffic:", &server{}, "127.0.0.1:9003")
	trial("handing off to a goroutine:", &server{async: true}, "127.0.0.1:9004")
}
