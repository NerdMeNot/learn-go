package main

import (
	"fmt"
	"net"
	"time"
)

func main() {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	fmt.Println("listening on :8080")

	conn, err := ln.Accept()
	if err != nil {
		panic(err)
	}
	conn.Read(make([]byte, 4096)) // read the request, and ignore it

	conn.Write([]byte("HTTP/1.1 200 OK\r\n" +
		"Content-Length: 6\r\n" +
		"\r\n" +
		"hello\n"))

	time.Sleep(time.Hour) // and leave the connection open
}
