package main

import (
	"fmt"
	"net"
	"strings"
)

var data = map[string]string{}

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
		serve(conn)
	}
}

func serve(conn net.Conn) {
	defer conn.Close()
	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf) // read a message
		if err != nil {
			return // they hung up
		}
		fmt.Println("got", n, "bytes") // so we can watch
		cmd := parse(buf[:n])          // find the words in it
		conn.Write([]byte(run(cmd)))   // do what it says, and answer
	}
}

// parse splits on \r\n. Line 0 is the count, and after that
// it's length, word, length, word. So the words are lines 2, 4, 6...
func parse(msg []byte) []string {
	lines := strings.Split(string(msg), "\r\n")
	var words []string
	for i := 2; i < len(lines); i += 2 {
		words = append(words, lines[i])
	}
	return words
}

func run(cmd []string) string {
	switch {
	case len(cmd) == 3 && strings.EqualFold(cmd[0], "set"):
		data[cmd[1]] = cmd[2]
		return "+OK\r\n"

	case len(cmd) == 2 && strings.EqualFold(cmd[0], "get"):
		value, ok := data[cmd[1]]
		if !ok {
			return "$-1\r\n"
		}
		return fmt.Sprintf("$%d\r\n%s\r\n", len(value), value)
	}
	return "-ERR no idea what you want\r\n"
}
