package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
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
	loading bool                     // true while we're re-reading the diary
)

// execute runs one command from a client, and if it changed something, writes it down.
func execute(cmd []string) string {
	mu.Lock()
	defer mu.Unlock()

	// "5 seconds from now" only means something now. Turn it into a date
	// first, so the date is what we run and the date is what we write down.
	if len(cmd) == 5 && strings.EqualFold(cmd[0], "set") && strings.EqualFold(cmd[3], "ex") {
		seconds, err := strconv.Atoi(cmd[4])
		if err != nil || seconds <= 0 {
			return resp.Error("ERR that's not a number of seconds")
		}
		when := time.Now().Add(time.Duration(seconds) * time.Second)
		cmd = []string{"SET", cmd[1], cmd[2], "PXAT", strconv.FormatInt(when.UnixMilli(), 10)}
	}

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
	loading = true
	r := bufio.NewReader(f)
	for {
		cmd, err := resp.ReadCommand(r)
		if err != nil {
			break // end of the diary
		}
		run(cmd)
	}
	loading = false
	diary = f
}

// lookup is how we read a key. If its time is up, we throw it away on the spot.
func lookup(key string) (string, bool) {
	// Nothing expires while we re-read the diary: an INCR in there
	// has to find the same number it found the first time.
	if when, ok := expires[key]; ok && !loading && time.Now().After(when) {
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
	// Go is happy to read "007" as 7. Redis only counts it as a number
	// if writing the number back out gives you the same text.
	if err != nil || strconv.FormatInt(n, 10) != value {
		return resp.Error("ERR value is not an integer or out of range")
	}
	if n == math.MaxInt64 {
		return resp.Error("ERR increment or decrement would overflow")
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

	case name == "set" && len(cmd) == 5 && strings.EqualFold(cmd[3], "pxat"):
		ms, err := strconv.ParseInt(cmd[4], 10, 64)
		if err != nil {
			return resp.Error("ERR that's not a date")
		}
		data[cmd[1]] = cmd[2]
		expires[cmd[1]] = time.UnixMilli(ms)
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

	if arity[name] {
		return resp.Error("ERR wrong number of arguments for '" + name + "' command")
	}
	msg := "ERR unknown command '" + cmd[0] + "', with args beginning with: "
	for _, arg := range cmd[1:] {
		msg += "'" + arg + "' "
	}
	return resp.Error(msg)
}

// The commands we do know. If we get this far with one of them,
// it had the wrong number of words.
var arity = map[string]bool{"get": true, "incr": true, "del": true, "dbsize": true}

func main() {
	addr := flag.String("addr", ":6379", "where to listen")
	flag.Parse()

	remember("appendonly.aof") // before we let anybody in
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		panic(err)
	}
	fmt.Println("listening on", *addr)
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
