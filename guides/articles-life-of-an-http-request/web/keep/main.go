package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

// readRequest reads one request and returns the path it asked for.
func readRequest(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n') // "GET /first HTTP/1.1\r\n"
	if err != nil {
		return "", err
	}
	_, rest, _ := strings.Cut(line, " ") // drop the "GET"
	path, _, _ := strings.Cut(rest, " ") // keep what's before " HTTP/1.1"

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

func serve(conn net.Conn, id int) {
	defer conn.Close()
	r := bufio.NewReader(conn)

	for {
		path, err := readRequest(r)
		if err != nil {
			return // they hung up
		}
		fmt.Printf("connection %d asked for %s\n", id, path)
		conn.Write([]byte("HTTP/1.1 200 OK\r\n" +
			"Content-Length: 6\r\n" +
			"\r\n" +
			"hello\n"))
	}
}

func main() {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	fmt.Println("listening on :8080")

	for id := 1; ; id++ {
		conn, err := ln.Accept()
		if err != nil {
			panic(err)
		}
		go serve(conn, id)
	}
}
