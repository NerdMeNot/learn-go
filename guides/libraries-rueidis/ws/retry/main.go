package main

import (
	"context"
	"fmt"
	"strings"

	"example.com/shop/flaky"
	"github.com/redis/rueidis"
)

const upstream = "localhost:6379"

func main() {
	ctx := context.Background()
	direct, err := rueidis.NewClient(rueidis.ClientOption{InitAddress: []string{upstream}})
	if err != nil {
		panic(err)
	}
	defer direct.Close()

	proxy := flaky.Start("127.0.0.1:0", upstream)
	client, err := rueidis.NewClient(rueidis.ClientOption{InitAddress: []string{proxy.Addr}})
	if err != nil {
		panic(err)
	}
	defer client.Close()

	direct.Do(ctx, direct.B().Set().Key("greeting").Value("hello").Build())

	// A write that is cut off after Redis ran it.
	proxy.CutAfter("incr")
	n, err := client.Do(ctx, client.B().Incr().Key("counter").Build()).AsInt64()
	fmt.Printf("INCR:               returned %d, err = %v\n", n, err)
	fmt.Printf("                    the counter in Redis is %s\n", get(direct, "counter"))

	// A read that is cut off after Redis ran it.
	direct.Do(ctx, direct.B().ConfigResetstat().Build())
	proxy.CutAfter("get")
	val, err := client.Do(ctx, client.B().Get().Key("greeting").Build()).ToString()
	fmt.Printf("GET:                returned %q, err = %v\n", val, err)
	fmt.Printf("                    Redis ran GET %s time(s)\n", calls(direct, "get"))

	// The same write, marked as safe to repeat.
	proxy.CutAfter("incr")
	n, err = client.Do(ctx, client.B().Incr().Key("counter2").Build().ToRetryable()).AsInt64()
	fmt.Printf("INCR, ToRetryable:  returned %d, err = %v\n", n, err)
	fmt.Printf("                    the counter in Redis is %s\n", get(direct, "counter2"))
}

func get(c rueidis.Client, key string) string {
	v, _ := c.Do(context.Background(), c.B().Get().Key(key).Build()).ToString()
	return v
}

// calls reads how many times Redis ran a command since CONFIG RESETSTAT.
func calls(c rueidis.Client, name string) string {
	info, _ := c.Do(context.Background(), c.B().Info().Section("commandstats").Build()).ToString()
	for _, line := range strings.Split(info, "\r\n") {
		if rest, ok := strings.CutPrefix(line, "cmdstat_"+name+":calls="); ok {
			return strings.SplitN(rest, ",", 2)[0]
		}
	}
	return "0"
}
