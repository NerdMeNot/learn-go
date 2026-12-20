package main

import (
	"fmt"
	"net"
)

func main() {
	ln, err := net.Listen("tcp", ":6379")
	if err != nil {
		panic(err)
	}
	fmt.Println("listening on :6379")

	for {
		conn, err := ln.Accept()
		if err != nil {
			panic(err)
		}
		buf := make([]byte, 1024)
		n, _ := conn.Read(buf)
		fmt.Printf("%q\n", buf[:n]) // %q shows us the invisible characters too
		conn.Write([]byte("+OK\r\n"))
		conn.Close()
	}
}
