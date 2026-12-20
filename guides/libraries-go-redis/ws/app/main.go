package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer rdb.Close()

	// A session that expires, and a counter that doesn't.
	rdb.Set(ctx, "session:42", "priya", 30*time.Minute)
	rdb.Set(ctx, "plan", "free", 0)

	name, err := rdb.Get(ctx, "session:42").Result()
	fmt.Printf("session:42 -> %q, err = %v\n", name, err)
	fmt.Println("expires in:", rdb.TTL(ctx, "session:42").Val())
	fmt.Println("plan expires in:", rdb.TTL(ctx, "plan").Val())

	for range 3 {
		rdb.Incr(ctx, "visits")
	}
	visits, _ := rdb.Get(ctx, "visits").Int()
	fmt.Println("visits:", visits)

	// A hash is a little map stored under one key.
	rdb.HSet(ctx, "user:1", "name", "Priya", "city", "Pune")
	fmt.Println("user:1:", rdb.HGetAll(ctx, "user:1").Val())

	// And a key that isn't there.
	missing := rdb.Get(ctx, "session:43")
	fmt.Printf("session:43 -> %q, err = %v\n", missing.Val(), missing.Err())
}
