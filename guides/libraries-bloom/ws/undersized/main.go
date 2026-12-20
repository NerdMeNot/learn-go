// A filter built for 1,000 items at a 1% false positive rate, filled with more and more.
package main

import (
	"fmt"

	"github.com/bits-and-blooms/bloom/v3"
)

func main() {
	f := bloom.NewWithEstimates(1000, 0.01)
	fmt.Println("built for 1000 items at 1%")
	fmt.Println("items added   wrong \"seen\" answers   ApproximatedSize")

	added := 0
	for _, target := range []int{1000, 2000, 5000, 10000, 100000} {
		for ; added < target; added++ {
			f.AddString(fmt.Sprint("user-", added))
		}
		wrong := 0
		const probes = 100_000
		for i := 0; i < probes; i++ {
			if f.TestString(fmt.Sprint("stranger-", i)) {
				wrong++
			}
		}
		fmt.Printf("%11d   %5.1f%% of %d   %16d\n", added, 100*float64(wrong)/probes, probes, f.ApproximatedSize())
	}
}
