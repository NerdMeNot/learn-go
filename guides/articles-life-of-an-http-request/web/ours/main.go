package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

var routes = map[string]func(w io.Writer){
	"/": hello,
}

func hello(w io.Writer) {
	fmt.Fprintln(w, "hello")
	time.Sleep(5 * time.Second)
}

func notFound(w io.Writer) {
	fmt.Fprintln(w, "404 page not found")
}

// readRequest reads one request and returns the path it asked for.
func readRequest(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	_, rest, _ := strings.Cut(line, " ")
	path, _, _ := strings.Cut(rest, " ")

	// Skip the headers. They end at the first empty line.
	for {
		header, err := r.ReadString('\n')
		if err != nil {
			return "", err
		}
		if header == "\r\n" {
			return path, nil
		}
	}
}

func serve(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReader(conn)

	for {
		path, err := readRequest(r)
		if err != nil {
			return // they hung up
		}

		handler, status := routes[path], "200 OK"
		if handler == nil {
			handler, status = notFound, "404 Not Found"
		}

		var body bytes.Buffer
		handler(&body)

		fmt.Fprintf(conn, "HTTP/1.1 %s\r\nContent-Length: %d\r\n\r\n", status, body.Len())
		conn.Write(body.Bytes())
	}
}

func main() {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	fmt.Println("listening on :8080")

	for {
		conn, err := ln.Accept()
		if err != nil {
			panic(err)
		}
		go serve(conn)
	}
}
