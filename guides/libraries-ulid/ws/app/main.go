package main

import (
	"fmt"
	"slices"
	"time"
	"uuid"

	"github.com/oklog/ulid/v2"
)

func main() {
	// Three IDs right now, then three more a few milliseconds later.
	var ids []ulid.ULID
	for range 3 {
		ids = append(ids, ulid.Make())
	}
	time.Sleep(5 * time.Millisecond)
	for range 3 {
		ids = append(ids, ulid.Make())
	}

	var texts []string
	for _, id := range ids {
		texts = append(texts, id.String())
		fmt.Println(id, "  ms since 1970:", id.Time())
	}
	fmt.Println("in the order they were made?", slices.IsSortedFunc(ids, ulid.ULID.Compare))
	fmt.Println("and as plain strings?       ", slices.IsSorted(texts))

	// Read one back: ten characters of time, sixteen of randomness.
	first, err := ulid.Parse(texts[0])
	if err != nil {
		panic(err)
	}
	fmt.Println()
	fmt.Println("time part:  ", texts[0][:10], "->", first.Timestamp().UTC().Format("2006-01-02 15:04:05.000"))
	fmt.Printf("random part: %s -> %x\n", texts[0][10:], first.Entropy())

	fmt.Println()
	fmt.Println("characters in a ULID:", len(texts[0]))
	fmt.Println("characters in a UUID:", len(uuid.NewV7().String()))
}
