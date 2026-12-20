// tap runs a command and prints what it says to the server.
//
//	tap curl localhost:9000/...
//
// It listens on :9000, passes every byte on to :8080 and back again, and when the command
// has finished, prints the conversation. HTTP/1.1 is printed as the text it is. HTTP/2 is
// binary, so it's printed frame by frame. A few dull headers (user-agent, date) are left out.
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
)

var dull = map[string]bool{
	"accept": true, "accept-encoding": true, "user-agent": true,
	"date": true, "host": true, ":authority": true, ":scheme": true, "vary": true,
}

// show says whether a header is worth printing. A client's grpc-accept-encoding is
// interesting (it's asking for compression); the server's copy of it isn't.
func show(who, name string) bool {
	if name == "grpc-accept-encoding" {
		return who == "client"
	}
	return !dull[name]
}

// event is one thing one side said: a set of headers, or some bytes.
type event struct {
	who     string
	headers []string
	data    []byte
}

var (
	mu     sync.Mutex
	events []*event
)

func add(e *event) {
	mu.Lock()
	defer mu.Unlock()
	// Bytes can arrive in several DATA frames. Print them as one.
	if n := len(events); e.headers == nil && n > 0 && events[n-1].headers == nil && events[n-1].who == e.who {
		events[n-1].data = append(events[n-1].data, e.data...)
		return
	}
	events = append(events, e)
}

func main() {
	listener, err := net.Listen("tcp", ":9000")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	go func() {
		client, err := listener.Accept()
		if err != nil {
			return
		}
		server, err := net.Dial("tcp", "localhost:8080")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		up, down := io.Pipe()
		upCopy, downCopy := io.Pipe()
		go listen("client", up)
		go listen("server", upCopy)
		go func() {
			io.Copy(io.MultiWriter(server, down), client)
			down.Close()
			server.(*net.TCPConn).CloseWrite()
		}()
		io.Copy(io.MultiWriter(client, downCopy), server)
		downCopy.Close()
		client.Close()
	}()

	cmd := exec.Command(os.Args[1], os.Args[2:]...)
	cmd.Stdin, cmd.Stderr = os.Stdin, nil
	cmd.Run()
	time.Sleep(300 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	for _, e := range events {
		if e.headers != nil {
			fmt.Printf("\n%s sent HEADERS\n", e.who)
			for _, h := range e.headers {
				fmt.Printf("    %s\n", h)
			}
		} else {
			fmt.Printf("\n%s sent DATA\n", e.who)
			printBody(e.data)
		}
	}
}

func listen(who string, r io.Reader) {
	defer io.Copy(io.Discard, r)
	br := bufio.NewReader(r)
	start, err := br.Peek(4)
	if err != nil {
		return
	}
	switch {
	case who == "client" && string(start) == "PRI ":
		br.Discard(len(http2.ClientPreface))
		frames(who, br)
	case who == "server" && string(start) != "HTTP":
		frames(who, br)
	default:
		http1(who, br)
	}
}

func frames(who string, r io.Reader) {
	f := http2.NewFramer(nil, r)
	f.ReadMetaHeaders = hpack.NewDecoder(4096, nil)
	for {
		frame, err := f.ReadFrame()
		if err != nil {
			return
		}
		switch frame := frame.(type) {
		case *http2.MetaHeadersFrame:
			lines := []string{}
			for _, h := range frame.Fields {
				if show(who, h.Name) && h.Name != "content-length" {
					lines = append(lines, fmt.Sprintf("%-21s %s", h.Name, h.Value))
				}
			}
			add(&event{who: who, headers: lines})
		case *http2.DataFrame:
			if len(frame.Data()) > 0 {
				add(&event{who: who, data: bytes.Clone(frame.Data())})
			}
		}
	}
}

func http1(who string, r *bufio.Reader) {
	var first string
	var header http.Header
	var body io.Reader
	var trailer func() http.Header
	if who == "client" {
		req, err := http.ReadRequest(r)
		if err != nil {
			return
		}
		first, header, body = req.Method+" "+req.RequestURI+" "+req.Proto, req.Header, req.Body
		trailer = func() http.Header { return req.Trailer }
	} else {
		res, err := http.ReadResponse(r, nil)
		if err != nil {
			return
		}
		first, header, body = res.Proto+" "+res.Status, res.Header, res.Body
		trailer = func() http.Header { return res.Trailer }
	}
	add(&event{who: who, headers: append([]string{first}, lines(who, header)...)})
	if data, _ := io.ReadAll(body); len(data) > 0 {
		add(&event{who: who, data: data})
	}
	if last := lines(who, trailer()); len(last) > 0 {
		add(&event{who: who, headers: append([]string{"(trailers)"}, last...)})
	}
}

func lines(who string, header http.Header) []string {
	var out []string
	for name, values := range header {
		if len(values) > 0 && show(who, strings.ToLower(name)) {
			out = append(out, name+": "+strings.Join(values, ", "))
		}
	}
	sort.Strings(out)
	return out
}

// printBody prints text as text and anything else as hex, a gRPC-style message per line.
func printBody(b []byte) {
	if printable(b) {
		fmt.Printf("    %s\n", bytes.TrimRight(b, "\n"))
		return
	}
	for len(b) > 0 {
		n := len(b)
		if len(b) >= 5 && (b[0] == 0x00 || b[0] == 0x80) {
			if size := 5 + int(b[1])<<24 + int(b[2])<<16 + int(b[3])<<8 + int(b[4]); size <= len(b) {
				n = size
			}
		}
		line := b[:n]
		if n > 5 && line[0] == 0x80 {
			fmt.Printf("    % x   then the text %q\n", line[:5], line[5:])
		} else {
			fmt.Printf("    % x\n", line)
		}
		b = b[n:]
	}
}

func printable(b []byte) bool {
	for _, c := range b {
		if (c < 0x20 && c != '\n') || c > 0x7e {
			return false
		}
	}
	return true
}
