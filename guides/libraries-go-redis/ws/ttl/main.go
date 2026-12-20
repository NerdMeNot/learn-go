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

	rdb.Set(ctx, "token", "v1", 10*time.Minute)
	fmt.Println("after Set v1, 10 minutes:", rdb.TTL(ctx, "token").Val())

	rdb.Set(ctx, "token", "v2", 0)
	fmt.Println("after Set v2, 0:         ", rdb.TTL(ctx, "token").Val())

	rdb.Set(ctx, "token", "v3", 10*time.Minute)
	rdb.Set(ctx, "token", "v4", redis.KeepTTL)
	fmt.Println("after Set v4, KeepTTL:   ", rdb.TTL(ctx, "token").Val())
}
