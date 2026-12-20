package main

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

const upstream = "localhost:6379"

// cutAfterIncr is a stand-in for a flaky network. It sits between the client
// and the real Redis. The first time it sees an INCR go by, it passes the
// command on, waits until Redis has surely run it, and then hangs up without
// passing the reply back.
func cutAfterIncr(armed *atomic.Bool) string {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	go func() {
		for {
			client, err := ln.Accept()
			if err != nil {
				return
			}
			server, err := net.Dial("tcp", upstream)
			if err != nil {
				client.Close()
				continue
			}
			var cut atomic.Bool
			go func() { // replies, unless we are about to hang up
				buf := make([]byte, 4096)
				for {
					n, err := server.Read(buf)
					if err != nil {
						return
					}
					if !cut.Load() {
						client.Write(buf[:n])
					}
				}
			}()
			go func() { // commands
				buf := make([]byte, 4096)
				for {
					n, err := client.Read(buf)
					if err != nil {
						server.Close()
						return
					}
					isIncr := bytes.Contains(bytes.ToLower(buf[:n]), []byte("incr"))
					if isIncr && armed.CompareAndSwap(true, false) {
						cut.Store(true)
						server.Write(buf[:n])
						time.Sleep(100 * time.Millisecond)
						client.Close()
						server.Close()
						return
					}
					server.Write(buf[:n])
				}
			}()
		}
	}()
	return ln.Addr().String()
}

func main() {
	ctx := context.Background()
	direct := redis.NewClient(&redis.Options{Addr: upstream})
	defer direct.Close()

	var armed atomic.Bool
	addr := cutAfterIncr(&armed)

	for _, maxRetries := range []int{3, -1} {
		key := fmt.Sprintf("counter-%d", maxRetries)
		rdb := redis.NewClient(&redis.Options{Addr: addr, MaxRetries: maxRetries})

		rdb.Ping(ctx) // connect first, so the cut happens on a working connection
		armed.Store(true)
		n, err := rdb.Incr(ctx, key).Result()
		fmt.Printf("MaxRetries %2d: Incr returned %d, err = %v\n", maxRetries, n, err)
		fmt.Printf("              the counter in Redis is %s\n", direct.Get(ctx, key).Val())
		rdb.Close()
	}
}
