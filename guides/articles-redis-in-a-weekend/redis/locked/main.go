package main

import (
	"bufio"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"

	"redis/resp"
)

var (
	mu   sync.Mutex
	data = map[string]string{}
)

func get(key string) (string, bool) {
	mu.Lock()         // take the pen
	defer mu.Unlock() // put it back
	value, ok := data[key]
	return value, ok
}

func set(key, value string) {
	mu.Lock()
	defer mu.Unlock()
	data[key] = value
}

func incr(key string) string {
	value, ok := get(key) // read the number
	if !ok {
		value = "0"
	}
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return resp.Error("ERR " + err.Error())
	}
	n++                                // add one
	set(key, strconv.FormatInt(n, 10)) // write it back
	return resp.Integer(n)
}

func run(cmd []string) string {
	switch {
	case len(cmd) == 3 && strings.EqualFold(cmd[0], "set"):
		set(cmd[1], cmd[2])
		return resp.OK

	case len(cmd) == 2 && strings.EqualFold(cmd[0], "get"):
		value, ok := get(cmd[1])
		if !ok {
			return resp.Nil
		}
		return resp.String(value)

	case len(cmd) == 2 && strings.EqualFold(cmd[0], "incr"):
		return incr(cmd[1])

	case len(cmd) == 1 && strings.EqualFold(cmd[0], "ping"):
		return resp.Simple("PONG")
	}
	return resp.Error("ERR no idea what you want")
}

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
			return
		}
		conn.Write([]byte(run(cmd)))
	}
}
