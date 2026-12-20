// A gnet server that shouts back whatever it is sent, and a client that talks to it.
package main

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"time"

	"github.com/panjf2000/gnet/v2"
)

// say prints gnet's own start-up message without its timestamp.
type say struct{}

func (say) Debugf(string, ...any) {}
func (say) Infof(format string, args ...any) {
	fmt.Printf("gnet says: "+format+"\n", args...)
}
func (say) Warnf(string, ...any)  {}
func (say) Errorf(string, ...any) {}
func (say) Fatalf(string, ...any) {}

type shouter struct {
	gnet.BuiltinEventEngine
	ready chan gnet.Engine
}

func (s *shouter) OnBoot(eng gnet.Engine) gnet.Action {
	s.ready <- eng
	return gnet.None
}

func (s *shouter) OnTraffic(c gnet.Conn) gnet.Action {
	buf, _ := c.Next(-1) // everything that has arrived
	c.Write(bytes.ToUpper(buf))
	return gnet.None
}

func main() {
	s := &shouter{ready: make(chan gnet.Engine, 1)}
	done := make(chan error, 1)
	go func() {
		// Run blocks until the engine stops.
		done <- gnet.Run(s, "tcp://127.0.0.1:9000", gnet.WithLogger(say{}))
	}()
	eng := <-s.ready

	conn, err := net.Dial("tcp", "127.0.0.1:9000")
	if err != nil {
		panic(err)
	}
	for _, msg := range []string{"hello, gnet", "a second message"} {
		conn.Write([]byte(msg))
		reply := make([]byte, 64)
		n, _ := conn.Read(reply)
		fmt.Printf("sent %q, got %q\n", msg, reply[:n])
	}
	fmt.Println("connections the engine counts:", eng.CountConnections())
	conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	fmt.Println("stop:", eng.Stop(ctx))
	fmt.Println("run returned:", <-done)
}
