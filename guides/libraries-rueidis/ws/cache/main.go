package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/rueidis"
)

func main() {
	ctx := context.Background()
	opt := rueidis.ClientOption{InitAddress: []string{"localhost:6379"}}
	reader, err := rueidis.NewClient(opt)
	if err != nil {
		panic(err)
	}
	defer reader.Close()
	writer, err := rueidis.NewClient(opt)
	if err != nil {
		panic(err)
	}
	defer writer.Close()

	writer.Do(ctx, writer.B().Set().Key("price").Value("10").Build())

	read := func(label string) {
		resp := reader.DoCache(ctx, reader.B().Get().Key("price").Cache(), time.Minute)
		val, err := resp.ToString()
		fmt.Printf("%-22s %q, %v, from memory: %v\n", label, val, err, resp.IsCacheHit())
	}

	read("first read:")
	read("second read:")

	writer.Do(ctx, writer.B().Set().Key("price").Value("12").Build())
	time.Sleep(100 * time.Millisecond)
	read("after the other client:")
	read("and again:")
}
