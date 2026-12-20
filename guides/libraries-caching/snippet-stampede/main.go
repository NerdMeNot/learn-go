// 100 goroutines ask for the same missing key at once: cache-aside with golang-lru,
// then otter's Get with a loader.
package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/maypok86/otter/v2"
)

var queries atomic.Int64

// query stands in for a slow database query.
func query(id int) string {
	queries.Add(1)
	time.Sleep(50 * time.Millisecond)
	return fmt.Sprintf("user-%d", id)
}

func main() {
	l, _ := lru.New[int, string](1000)
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if _, ok := l.Get(7); !ok {
				l.Add(7, query(7))
			}
		})
	}
	wg.Wait()
	fmt.Println("golang-lru, Get then Add: queries run:", queries.Load())

	queries.Store(0)
	o := otter.Must(&otter.Options[int, string]{MaximumSize: 1000})
	loader := otter.LoaderFunc[int, string](func(ctx context.Context, id int) (string, error) {
		return query(id), nil
	})
	for range 100 {
		wg.Go(func() {
			if _, err := o.Get(context.Background(), 7, loader); err != nil {
				panic(err)
			}
		})
	}
	wg.Wait()
	fmt.Println("otter, Get with a loader: queries run:", queries.Load())
}
