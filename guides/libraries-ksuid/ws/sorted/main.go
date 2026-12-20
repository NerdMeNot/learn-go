// Sorting 20,000 IDs that are already in order, which is how a list of IDs usually arrives.
package main

import (
	"fmt"
	"log"
	"math/rand"
	"slices"
	"time"

	"github.com/segmentio/ksuid"
)

func main() {
	const n = 20000
	start := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

	inOrder := make([]ksuid.KSUID, n)
	for i := range inOrder {
		id, err := ksuid.NewRandomWithTime(start.Add(time.Duration(i) * time.Second))
		if err != nil {
			log.Fatal(err)
		}
		inOrder[i] = id
	}
	shuffled := slices.Clone(inOrder)
	rand.Shuffle(n, func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })

	fmt.Printf("%d IDs\n", n)
	fmt.Println("ksuid.Sort, already in order:", timeIt(func() { ksuid.Sort(slices.Clone(inOrder)) }))
	fmt.Println("ksuid.Sort, shuffled:        ", timeIt(func() { ksuid.Sort(slices.Clone(shuffled)) }))
	fmt.Println("slices.SortFunc, in order:   ", timeIt(func() { slices.SortFunc(slices.Clone(inOrder), ksuid.Compare) }))
	fmt.Println("slices.SortFunc, shuffled:   ", timeIt(func() { slices.SortFunc(slices.Clone(shuffled), ksuid.Compare) }))
}

func timeIt(f func()) time.Duration {
	t := time.Now()
	f()
	return time.Since(t).Round(time.Microsecond)
}
