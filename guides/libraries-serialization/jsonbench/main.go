// The benchmarks are in bench_test.go; main prints the size of the batch.
package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	b, err := json.Marshal(batch)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%d orders, %d bytes of JSON\n", len(batch), len(b))
}
