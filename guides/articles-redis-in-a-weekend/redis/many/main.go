package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"

	"redis/resp"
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
		go serve(conn)
	}
}

func serve(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	for {
		cmd, err := resp.ReadCommand(r)
		if err != nil {
			return // they hung up, or sent nonsense
		}
		conn.Write([]byte(run(cmd)))
	}
}

func run(cmd []string) string {
	switch {
	case len(cmd) == 3 && strings.EqualFold(cmd[0], "set"):
		data[cmd[1]] = cmd[2]
		return resp.OK

	case len(cmd) == 2 && strings.EqualFold(cmd[0], "get"):
		value, ok := data[cmd[1]]
		if !ok {
			return resp.Nil
		}
		return resp.String(value)

	case len(cmd) == 1 && strings.EqualFold(cmd[0], "ping"):
		return resp.Simple("PONG")
	}
	return resp.Error("ERR no idea what you want")
}
