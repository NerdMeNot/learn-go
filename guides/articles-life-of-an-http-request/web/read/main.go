package main

import (
	"fmt"
	"net"
	"strings"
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
	fmt.Println("somebody connected")

	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	if err != nil {
		panic(err)
	}
	fmt.Printf("they sent %d bytes:\n", n)
	for _, line := range strings.SplitAfter(string(buf[:n]), "\n") {
		if line != "" {
			fmt.Printf("  %q\n", line)
		}
	}

	conn.Close()
}
