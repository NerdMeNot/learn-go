// "Have I seen this link?" for a tiny crawler, then the same question for a million URLs.
package main

import (
	"fmt"

	"github.com/bits-and-blooms/bloom/v3"
)

func pageURL(i int) string {
	return fmt.Sprintf("https://example.com/page/%d", i)
}

func main() {
	links := []string{"/", "/about", "/blog", "/about", "/blog/hello", "/", "/blog/hello", "/contact"}

	seen := bloom.NewWithEstimates(1000, 0.01)
	for _, link := range links {
		if seen.TestOrAddString(link) {
			fmt.Println("skip ", link)
			continue
		}
		fmt.Println("fetch", link)
	}

	const n = 1_000_000
	f := bloom.NewWithEstimates(n, 0.01)
	fmt.Printf("\nroom for %d URLs at 1%%: %d bits (%.2f MB), %d hash functions\n",
		n, f.Cap(), float64(f.Cap())/8/1e6, f.K())

	for i := 0; i < n; i++ {
		f.AddString(pageURL(i))
	}

	missing := 0
	for i := 0; i < n; i++ {
		if !f.TestString(pageURL(i)) {
			missing++
		}
	}
	wrong := 0
	for i := n; i < 2*n; i++ {
		if f.TestString(pageURL(i)) {
			wrong++
		}
	}
	fmt.Printf("added URLs it says it hasn't seen: %d of %d\n", missing, n)
	fmt.Printf("new URLs it says it has seen:      %d of %d (%.2f%%)\n", wrong, n, 100*float64(wrong)/n)
}
