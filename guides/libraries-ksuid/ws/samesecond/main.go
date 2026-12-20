// Eight IDs made in a loop, then eight made from a Sequence.
package main

import (
	"fmt"
	"log"

	"github.com/segmentio/ksuid"
)

func main() {
	var ids []ksuid.KSUID
	for i := 0; i < 8; i++ {
		ids = append(ids, ksuid.New())
	}
	fmt.Println("eight from ksuid.New():")
	for _, id := range ids {
		fmt.Println(" ", id, id.Timestamp())
	}
	fmt.Println("in the order I made them?", ksuid.IsSorted(ids))

	seq := ksuid.Sequence{Seed: ksuid.New()}
	ids = ids[:0]
	for i := 0; i < 8; i++ {
		id, err := seq.Next()
		if err != nil {
			log.Fatal(err)
		}
		ids = append(ids, id)
	}
	fmt.Println("\neight from a Sequence:")
	for _, id := range ids {
		fmt.Println(" ", id, id.Timestamp())
	}
	fmt.Println("in the order I made them?", ksuid.IsSorted(ids))

	made := len(ids)
	for {
		if _, err := seq.Next(); err != nil {
			fmt.Printf("\nthe sequence gave up after %d: %v\n", made, err)
			break
		}
		made++
	}
}
