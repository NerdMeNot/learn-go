// How many goroutines does a server need for 2,000 connections that are all just sitting there?
package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"runtime"
	"syscall"
	"time"

	"example.com/gnetdemo/quiet"
	"github.com/panjf2000/gnet/v2"
)

const conns = 2000

type echo struct {
	gnet.BuiltinEventEngine
	ready chan gnet.Engine
}

func (e *echo) OnBoot(eng gnet.Engine) gnet.Action { e.ready <- eng; return gnet.None }

func (e *echo) OnTraffic(c gnet.Conn) gnet.Action {
	buf, _ := c.Next(-1)
	c.Write(buf)
	return gnet.None
}

// dialAll opens n connections, sends each one a byte and waits for the echo, so we know
// the server has really accepted and registered every one.
func dialAll(addr string, n int) []net.Conn {
	all := make([]net.Conn, 0, n)
	one := make([]byte, 1)
	for i := 0; i < n; i++ {
		c, err := net.Dial("tcp", addr)
		if err != nil {
			panic(err)
		}
		c.Write([]byte("x"))
		if _, err := io.ReadFull(c, one); err != nil {
			panic(err)
		}
		all = append(all, c)
	}
	return all
}

func closeAll(all []net.Conn) {
	for _, c := range all {
		c.Close()
	}
	time.Sleep(300 * time.Millisecond)
}

func main() {
	// Two thousand client sockets and two thousand server sockets: raise our file limit.
	var lim syscall.Rlimit
	syscall.Getrlimit(syscall.RLIMIT_NOFILE, &lim)
	lim.Cur = lim.Max
	syscall.Setrlimit(syscall.RLIMIT_NOFILE, &lim)

	base := runtime.NumGoroutine()
	fmt.Printf("goroutines before any server: %d (this machine has %d CPUs)\n", base, runtime.NumCPU())

	// 1. The usual way: net.Listen, and one goroutine for each connection.
	ln, err := net.Listen("tcp", "127.0.0.1:9001")
	if err != nil {
		panic(err)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				io.Copy(c, c)
			}()
		}
	}()
	all := dialAll("127.0.0.1:9001", conns)
	fmt.Printf("net, %d connections open: %d goroutines\n", conns, runtime.NumGoroutine())
	closeAll(all)
	ln.Close()
	time.Sleep(300 * time.Millisecond)

	// 2. gnet: the same echo, on the engine's event loops.
	e := &echo{ready: make(chan gnet.Engine, 1)}
	go gnet.Run(e, "tcp://127.0.0.1:9002", gnet.WithMulticore(true), gnet.WithLogger(quiet.Logger))
	eng := <-e.ready
	all = dialAll("127.0.0.1:9002", conns)
	fmt.Printf("gnet, %d connections open: %d goroutines (the engine counts %d connections)\n",
		conns, runtime.NumGoroutine(), eng.CountConnections())
	closeAll(all)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	eng.Stop(ctx)
}
