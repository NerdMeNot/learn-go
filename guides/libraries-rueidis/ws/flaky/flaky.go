// Package flaky is a stand-in for a bad network. It sits between a client and
// the real Redis and can hang up on command.
package flaky

import (
	"bytes"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// Proxy forwards every connection to upstream.
type Proxy struct {
	Addr string // where clients should connect

	ln       net.Listener
	upstream string
	mu       sync.Mutex
	conns    []net.Conn
	cutOn    atomic.Value // the command name to hang up after, once
}

// Start listens on listen (use "127.0.0.1:0" for any free port) and forwards to upstream.
func Start(listen, upstream string) *Proxy {
	ln, err := net.Listen("tcp", listen)
	if err != nil {
		panic(err)
	}
	p := &Proxy{Addr: ln.Addr().String(), ln: ln, upstream: upstream}
	p.cutOn.Store("")
	go p.accept()
	return p
}

// CutAfter makes the proxy pass the next command named name on to Redis, wait
// until Redis has surely run it, and then hang up without passing the reply back.
func (p *Proxy) CutAfter(name string) { p.cutOn.Store(name) }

// Stop closes the listener and every connection, like a server that went away.
func (p *Proxy) Stop() {
	p.ln.Close()
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, c := range p.conns {
		c.Close()
	}
}

func (p *Proxy) accept() {
	for {
		client, err := p.ln.Accept()
		if err != nil {
			return
		}
		server, err := net.Dial("tcp", p.upstream)
		if err != nil {
			client.Close()
			continue
		}
		p.mu.Lock()
		p.conns = append(p.conns, client, server)
		p.mu.Unlock()
		go p.serve(client, server)
	}
}

func (p *Proxy) serve(client, server net.Conn) {
	var cut atomic.Bool
	go func() { // replies, unless we are about to hang up
		buf := make([]byte, 64*1024)
		for {
			n, err := server.Read(buf)
			if err != nil {
				return
			}
			if !cut.Load() {
				client.Write(buf[:n])
			}
		}
	}()
	buf := make([]byte, 64*1024) // commands
	for {
		n, err := client.Read(buf)
		if err != nil {
			server.Close()
			return
		}
		name, _ := p.cutOn.Load().(string)
		if name != "" && bytes.Contains(bytes.ToLower(buf[:n]), []byte(name)) &&
			p.cutOn.CompareAndSwap(name, "") {
			cut.Store(true)
			server.Write(buf[:n])
			time.Sleep(100 * time.Millisecond)
			client.Close()
			server.Close()
			return
		}
		server.Write(buf[:n])
	}
}
