package main

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	// Nothing is listening on port 1.
	bad := redis.NewClient(&redis.Options{Addr: "localhost:1"})
	fmt.Println("NewClient returned, no error to check")
	start := time.Now()
	err := bad.Ping(ctx).Err()
	fmt.Printf("first command: %v\n", err)
	fmt.Println("it took more than 100ms:", time.Since(start) > 100*time.Millisecond)
	bad.Close()

	// What you get when you set nothing.
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer rdb.Close()
	opt := rdb.Options()
	fmt.Println("protocol:", opt.Protocol)
	fmt.Println("pool size is 10 x GOMAXPROCS:", opt.PoolSize == 10*runtime.GOMAXPROCS(0))
	fmt.Println("max retries:", opt.MaxRetries)

	info, _ := rdb.Do(ctx, "client", "info").Text()
	for _, field := range strings.Fields(info) {
		if strings.HasPrefix(field, "resp=") {
			fmt.Println("the server says:", field)
		}
	}
}
