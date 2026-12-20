package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"redis/resp"
)

var (
	mu      sync.Mutex
	data    = map[string]string{}
	expires = map[string]time.Time{} // only the keys that have a use-by date
	diary   *os.File                 // everything that ever changed anything
)

// execute runs one command from a client, and if it changed something, writes it down.
func execute(cmd []string) string {
	mu.Lock()
	defer mu.Unlock()

	reply := run(cmd)
	if changesThings(cmd) && !strings.HasPrefix(reply, "-") {
		if _, err := diary.WriteString(resp.Command(cmd)); err != nil {
			panic(err)
		}
	}
	return reply
}

func changesThings(cmd []string) bool {
	switch strings.ToLower(cmd[0]) {
	case "set", "del", "incr":
		return true
	}
	return false
}

// remember reads the diary from the top and does everything in it again.
func remember(path string) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		panic(err)
	}
	r := bufio.NewReader(f)
	for {
		cmd, err := resp.ReadCommand(r)
		if err != nil {
			break // end of the diary
		}
		run(cmd)
	}
	diary = f
}

// lookup is how we read a key. If its time is up, we throw it away on the spot.
func lookup(key string) (string, bool) {
	if when, ok := expires[key]; ok && time.Now().After(when) {
		remove(key)
	}
	value, ok := data[key]
	return value, ok
}

func remove(key string) {
	delete(data, key)
	delete(expires, key)
}

// sweep is the cleaner. Ten times a second it has a look around.
func sweep() {
	for range time.Tick(100 * time.Millisecond) {
		for expireSome() > 5 {
			// more than a quarter of them were dead. There are probably more.
		}
	}
}

// expireSome checks up to 20 keys, deletes the ones whose time is up,
// and says how many that was.
func expireSome() (dead int) {
	mu.Lock()
	defer mu.Unlock()

	checked := 0
	for key, when := range expires { // Go starts this loop somewhere random
		if checked == 20 {
			break
		}
		checked++
		if time.Now().After(when) {
			remove(key)
			dead++
		}
	}
	return dead
}

func incr(key string) string {
	value, ok := lookup(key)
	if !ok {
		value = "0"
	}
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return resp.Error("ERR " + err.Error())
	}
	n++
	data[key] = strconv.FormatInt(n, 10)
	return resp.Integer(n)
}

func run(cmd []string) string {
	name := strings.ToLower(cmd[0])
	switch {
	case name == "set" && len(cmd) == 3:
		remove(cmd[1])
		data[cmd[1]] = cmd[2]
		return resp.OK

	case name == "set" && len(cmd) == 5 && strings.EqualFold(cmd[3], "ex"):
		seconds, err := strconv.Atoi(cmd[4])
		if err != nil || seconds <= 0 {
			return resp.Error("ERR that's not a number of seconds")
		}
		data[cmd[1]] = cmd[2]
		expires[cmd[1]] = time.Now().Add(time.Duration(seconds) * time.Second)
		return resp.OK

	case name == "get" && len(cmd) == 2:
		value, ok := lookup(cmd[1])
		if !ok {
			return resp.Nil
		}
		return resp.String(value)

	case name == "del" && len(cmd) == 2:
		if _, ok := lookup(cmd[1]); !ok {
			return resp.Integer(0)
		}
		remove(cmd[1])
		return resp.Integer(1)

	case name == "incr" && len(cmd) == 2:
		return incr(cmd[1])

	case name == "dbsize" && len(cmd) == 1:
		return resp.Integer(int64(len(data)))

	case name == "ping" && len(cmd) == 1:
		return resp.Simple("PONG")
	}
	return resp.Error("ERR no idea what you want")
}

func main() {
	remember("appendonly.aof") // before we let anybody in
	ln, err := net.Listen("tcp", ":6379")
	if err != nil {
		panic(err)
	}
	fmt.Println("listening on :6379")
	go sweep()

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
		if err != nil || len(cmd) == 0 {
			return
		}
		conn.Write([]byte(execute(cmd)))
	}
}
