// A product page with a cache in front of Postgres. 1,000 requests for the same product
// arrive at once, before it's cached: first with a map and a mutex, then with otter.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/maypok86/otter/v2"
)

type Product struct {
	Name  string
	Cents int
}

var (
	pool    *pgxpool.Pool
	queries atomic.Int64
)

// loadProduct is the slow part. pg_sleep makes the query take 50ms, like a real one on a bad day.
func loadProduct(ctx context.Context, id int) (Product, error) {
	queries.Add(1)
	var p Product
	err := pool.QueryRow(ctx,
		`SELECT name, cents FROM products, pg_sleep(0.05) WHERE id = $1`, id,
	).Scan(&p.Name, &p.Cents)
	return p, err
}

// withMap is the cache most of us write first.
func withMap() func(context.Context, int) (Product, error) {
	var mu sync.Mutex
	cache := map[int]Product{}

	return func(ctx context.Context, id int) (Product, error) {
		mu.Lock()
		p, ok := cache[id]
		mu.Unlock()
		if ok {
			return p, nil
		}

		p, err := loadProduct(ctx, id)
		if err != nil {
			return p, err
		}
		mu.Lock()
		cache[id] = p
		mu.Unlock()
		return p, nil
	}
}

// withOtter hands otter the same function and lets it decide when to call it.
func withOtter() func(context.Context, int) (Product, error) {
	cache := otter.Must(&otter.Options[int, Product]{
		MaximumSize:      10_000,
		ExpiryCalculator: otter.ExpiryWriting[int, Product](5 * time.Minute),
	})
	loader := otter.LoaderFunc[int, Product](loadProduct)

	return func(ctx context.Context, id int) (Product, error) {
		return cache.Get(ctx, id, loader)
	}
}

func rush(name string, get func(context.Context, int) (Product, error)) {
	queries.Store(0)
	var wg sync.WaitGroup
	var served atomic.Int64
	start := make(chan struct{})
	for range 1000 {
		wg.Go(func() {
			<-start
			p, err := get(context.Background(), 42)
			if err != nil {
				log.Fatal(err)
			}
			if p.Name == "kettle" {
				served.Add(1)
			}
		})
	}
	began := time.Now()
	close(start)
	wg.Wait()
	fmt.Printf("%-17s  served: %d   queries to Postgres: %4d   all done in %v\n",
		name, served.Load(), queries.Load(), time.Since(began).Round(10*time.Millisecond))
}

func main() {
	ctx := context.Background()
	var err error
	pool, err = pgxpool.New(ctx, os.Getenv("DATABASE_URL")+"?pool_max_conns=10")
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS products (id int PRIMARY KEY, name text NOT NULL, cents int NOT NULL);
		INSERT INTO products VALUES (42, 'kettle', 3900) ON CONFLICT DO NOTHING;`)
	if err != nil {
		log.Fatal(err)
	}

	rush("a map and a mutex", withMap())
	rush("otter", withOtter())
}
