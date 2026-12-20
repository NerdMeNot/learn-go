// TCP has no message boundaries, and gnet doesn't add any. This server reads lines.
package main

import (
	"context"
	"fmt"
	"net"
	"time"

	"example.com/gnetdemo/quiet"
	"github.com/panjf2000/gnet/v2"
)

type lines struct {
	gnet.BuiltinEventEngine
	ready chan gnet.Engine
}

func (l *lines) OnBoot(eng gnet.Engine) gnet.Action { l.ready <- eng; return gnet.None }

func (l *lines) OnTraffic(c gnet.Conn) gnet.Action {
	for {
		pending, _ := c.Peek(-1) // look, without consuming
		end := -1
		for i, b := range pending {
			if b == '\n' {
				end = i
				break
			}
		}
		if end < 0 {
			fmt.Printf("  server: %d bytes waiting, no newline yet\n", len(pending))
			return gnet.None
		}
		line, _ := c.Next(end + 1) // now consume exactly one line
		fmt.Printf("  server: got line %q\n", line[:end])
	}
}

func main() {
	l := &lines{ready: make(chan gnet.Engine, 1)}
	go gnet.Run(l, "tcp://127.0.0.1:9007", gnet.WithLogger(quiet.Logger))
	eng := <-l.ready

	conn, err := net.Dial("tcp", "127.0.0.1:9007")
	if err != nil {
		panic(err)
	}
	fmt.Println(`client: write "set name=ada\nget na" in one go (one line and a bit)`)
	conn.Write([]byte("set name=ada\nget na"))
	time.Sleep(200 * time.Millisecond)
	fmt.Println(`client: write "me\n"`)
	conn.Write([]byte("me\n"))
	time.Sleep(200 * time.Millisecond)
	conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	eng.Stop(ctx)
}
