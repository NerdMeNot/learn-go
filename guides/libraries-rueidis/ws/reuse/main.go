package main

import (
	"context"
	"fmt"

	"github.com/redis/rueidis"
)

func main() {
	ctx := context.Background()
	client, err := rueidis.NewClient(rueidis.ClientOption{InitAddress: []string{"localhost:6379"}})
	if err != nil {
		panic(err)
	}
	defer client.Close()

	client.Do(ctx, client.B().Set().Key("greeting").Value("hello").Build())

	// Pinned: the command is yours to keep, so use it as often as you like.
	pinned := client.B().Get().Key("greeting").Build().Pin()
	for i := 1; i <= 2; i++ {
		val, err := client.Do(ctx, pinned).ToString()
		fmt.Printf("pinned, use %d:   %q, %v\n", i, val, err)
	}

	// Not pinned: the first Do hands the command back to a pool.
	get := client.B().Get().Key("greeting").Build()
	for i := 1; i <= 2; i++ {
		val, err := client.Do(ctx, get).ToString()
		fmt.Printf("unpinned, use %d: %q, %v\n", i, val, err)
	}
}
