// A price cached "for three seconds", read four times a second, two ways.
// The price in the database changes from $39 to $25 half a second in.
package main

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/maypok86/otter/v2"
)

var priceInDatabase atomic.Int64

func run(name string, expiry otter.ExpiryCalculator[string, int64]) {
	priceInDatabase.Store(39)
	cache := otter.Must(&otter.Options[string, int64]{
		MaximumSize:      100,
		ExpiryCalculator: expiry,
	})
	load := otter.LoaderFunc[string, int64](func(ctx context.Context, key string) (int64, error) {
		return priceInDatabase.Load(), nil
	})
	time.AfterFunc(500*time.Millisecond, func() { priceInDatabase.Store(25) })

	fmt.Println(name)
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	for i := 0; i <= 48; i++ {
		price, _ := cache.Get(context.Background(), "kettle", load)
		if i == 4 || i == 24 || i == 48 {
			fmt.Printf("  after %2ds   cache says $%d   database says $%d\n",
				i/4, price, priceInDatabase.Load())
		}
		<-tick.C
	}
}

func main() {
	run("ExpiryAccessing(3s)", otter.ExpiryAccessing[string, int64](3*time.Second))
	run("ExpiryWriting(3s)", otter.ExpiryWriting[string, int64](3*time.Second))
}
