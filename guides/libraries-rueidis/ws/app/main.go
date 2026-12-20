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

	// A session that expires in ten minutes.
	err = client.Do(ctx, client.B().Set().Key("session:42").Value("priya").ExSeconds(600).Build()).Error()
	fmt.Println("set:", err)

	val, err := client.Do(ctx, client.B().Get().Key("session:42").Build()).ToString()
	fmt.Printf("get: %q, %v\n", val, err)

	ttl, err := client.Do(ctx, client.B().Ttl().Key("session:42").Build()).AsInt64()
	fmt.Println("ttl:", ttl, err)

	// A key that was never set.
	val, err = client.Do(ctx, client.B().Get().Key("session:43").Build()).ToString()
	fmt.Printf("missing: %q, %v\n", val, err)
	fmt.Println("is it a nil reply?", rueidis.IsRedisNil(err))

	// A counter, and a hash.
	n, err := client.Do(ctx, client.B().Incr().Key("visits").Build()).AsInt64()
	fmt.Println("visits:", n, err)

	err = client.Do(ctx, client.B().Hset().Key("user:1").FieldValue().FieldValue("name", "Priya").FieldValue("plan", "pro").Build()).Error()
	fmt.Println("hset:", err)
	user, err := client.Do(ctx, client.B().Hgetall().Key("user:1").Build()).AsStrMap()
	fmt.Println("user:", user, err)

	// Three lookups in one round trip. Number 2 is not there.
	client.Do(ctx, client.B().Set().Key("name:1").Value("Priya").Build())
	client.Do(ctx, client.B().Set().Key("name:3").Value("Tomás").Build())
	cmds := make(rueidis.Commands, 0, 3)
	for _, id := range []string{"1", "2", "3"} {
		cmds = append(cmds, client.B().Get().Key("name:"+id).Build())
	}
	for i, resp := range client.DoMulti(ctx, cmds...) {
		name, err := resp.ToString()
		fmt.Printf("user %d: %q, %v\n", i+1, name, err)
	}
}
