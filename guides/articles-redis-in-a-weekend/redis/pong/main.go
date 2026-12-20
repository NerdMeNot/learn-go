package main

import (
	"fmt"
	"net"
)

func main() {
	ln, err := net.Listen("tcp", ":6379") // 6379 is the port Redis uses
	if err != nil {
		panic(err)
	}
	fmt.Println("listening on :6379")

	for {
		conn, err := ln.Accept() // wait for somebody to connect
		if err != nil {
			panic(err)
		}
		conn.Read(make([]byte, 1024))   // listen to what they have to say
		conn.Write([]byte("+PONG\r\n")) // ignore it completely
		conn.Close()
	}
}
