// Combining filters built by two workers, saving one to bytes and loading it back,
// and what Merge says when the filters were sized differently.
package main

import (
	"bytes"
	"fmt"

	"github.com/bits-and-blooms/bloom/v3"
)

func main() {
	workerA := bloom.NewWithEstimates(1000, 0.01)
	workerB := bloom.NewWithEstimates(1000, 0.01)
	workerA.AddString("alice")
	workerA.AddString("bob")
	workerB.AddString("carol")

	err := workerA.Merge(workerB)
	fmt.Println("merge error:", err)
	fmt.Println("after merge, carol:", workerA.TestString("carol"))

	var buf bytes.Buffer
	written, err := workerA.WriteTo(&buf)
	fmt.Println("\nwritten:", written, "bytes, error:", err)

	var loaded bloom.BloomFilter
	read, err := loaded.ReadFrom(&buf)
	fmt.Println("read:   ", read, "bytes, error:", err)
	fmt.Println("same filter:", loaded.Equal(workerA), " bob:", loaded.TestString("bob"))

	stricter := bloom.NewWithEstimates(1000, 0.001)
	fmt.Println("\nmerge a differently sized filter:", workerA.Merge(stricter))

	counted := bloom.NewWithEstimates(5000, 0.01)
	for i := 0; i < 5000; i++ {
		counted.AddString(fmt.Sprint("item-", i))
	}
	fmt.Println("\nadded 5000 items, ApproximatedSize says:", counted.ApproximatedSize())
}
