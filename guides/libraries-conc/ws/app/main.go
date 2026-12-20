// Five photos, two workers at a time, two of the photos are not images.
package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/sourcegraph/conc/iter"
	"github.com/sourcegraph/conc/pool"
)

// resize pretends to work for a while, and returns the new width.
func resize(name string) (int, error) {
	time.Sleep(time.Duration(len(name)) * 10 * time.Millisecond)
	if strings.HasPrefix(name, "bad") {
		return 0, fmt.Errorf("%s: not an image", name)
	}
	return len(name) * 100, nil
}

func main() {
	photos := []string{"sunset.jpg", "cat.jpg", "bad1.jpg", "dog.jpg", "bad2.jpg"}

	p := pool.NewWithResults[int]().WithMaxGoroutines(2).WithErrors()
	for _, name := range photos {
		p.Go(func() (int, error) { return resize(name) })
	}
	widths, err := p.Wait()
	fmt.Println("pool widths:", widths)
	fmt.Println("pool error:")
	fmt.Println(err)

	mapped, err := iter.MapErr(photos, func(name *string) (int, error) {
		return resize(*name)
	})
	fmt.Println("iter widths:", mapped)
	fmt.Println("iter error:")
	fmt.Println(err)
}
