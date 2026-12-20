package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// nameOf is what most of us write first.
func nameOf(ctx context.Context, rdb *redis.Client, id string) (string, error) {
	name, err := rdb.Get(ctx, "name:"+id).Result()
	if err != nil {
		return "", fmt.Errorf("lookup failed: %w", err)
	}
	return name, nil
}

func main() {
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer rdb.Close()

	rdb.Set(ctx, "name:1", "Priya", 0)
	rdb.Set(ctx, "name:3", "Tomás", 0)

	_, err := nameOf(ctx, rdb, "2")
	fmt.Println("user 2:", err)
	fmt.Println("is it redis.Nil?", errors.Is(err, redis.Nil))

	// Three lookups in one round trip. User 2 is still not there.
	pipe := rdb.Pipeline()
	cmds := []*redis.StringCmd{
		pipe.Get(ctx, "name:1"),
		pipe.Get(ctx, "name:2"),
		pipe.Get(ctx, "name:3"),
	}
	_, err = pipe.Exec(ctx)
	fmt.Println("Exec:", err)
	for i, cmd := range cmds {
		fmt.Printf("user %d: %q, %v\n", i+1, cmd.Val(), cmd.Err())
	}
}
