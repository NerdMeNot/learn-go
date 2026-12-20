package main

import (
	"context"
	"fmt"
	"time"

	"example.com/shop/flaky"
	"github.com/redis/rueidis"
)

func main() {
	// There is nobody at this address yet.
	_, err := rueidis.NewClient(rueidis.ClientOption{InitAddress: []string{"127.0.0.1:6400"}})
	fmt.Println("NewClient with no server:", err)

	// Now there is, and two clients connect to it.
	proxy := flaky.Start("127.0.0.1:6400", "localhost:6379")
	opt := rueidis.ClientOption{InitAddress: []string{"127.0.0.1:6400"}}
	retrying, err := rueidis.NewClient(opt)
	if err != nil {
		panic(err)
	}
	opt.DisableRetry = true
	once, err := rueidis.NewClient(opt)
	if err != nil {
		panic(err)
	}
	defer once.Close()

	proxy.Stop() // the server goes away

	get := func(ctx context.Context, client rueidis.Client) (time.Duration, error) {
		start := time.Now()
		err := client.Do(ctx, client.B().Get().Key("greeting").Build()).Error()
		return time.Since(start), err
	}

	took, err := get(context.Background(), once)
	fmt.Printf("DisableRetry:          gave up after %v: %v\n", took.Round(time.Second), err)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	took, err = get(ctx, retrying)
	fmt.Printf("2s timeout:            gave up before the deadline: %v: %v\n", took < 2*time.Second, err)

	// No timeout at all.
	done := make(chan error, 1)
	go func() {
		_, err := get(context.Background(), retrying)
		done <- err
	}()
	select {
	case err := <-done:
		fmt.Println("no timeout:            gave up:", err)
	case <-time.After(3 * time.Second):
		fmt.Println("no timeout:            still trying after 3s")
		retrying.Close()
		fmt.Println("after Close:          ", <-done)
	}
}
