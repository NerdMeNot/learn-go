// Make IDs two ways: random (version 4) and time-ordered (version 7),
// then ask whether each batch comes out sorted.
package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
)

func main() {
	var random, ordered []string
	for range 8 {
		random = append(random, uuid.NewString())

		id, err := uuid.NewV7()
		if err != nil {
			panic(err)
		}
		ordered = append(ordered, id.String())
	}

	fmt.Println("version 4 (random):")
	for _, s := range random {
		fmt.Println("  ", s)
	}
	fmt.Println("  sorted as generated?", slices.IsSorted(random))

	fmt.Println("\nversion 7 (time-ordered):")
	for _, s := range ordered {
		fmt.Println("  ", s)
	}
	fmt.Println("  sorted as generated?", slices.IsSorted(ordered))

	// The first 48 bits of a version 7 UUID are the Unix time in milliseconds.
	id := uuid.MustParse(ordered[0])
	ms := int64(id[0])<<40 | int64(id[1])<<32 | int64(id[2])<<24 |
		int64(id[3])<<16 | int64(id[4])<<8 | int64(id[5])
	born := time.UnixMilli(ms).UTC()
	fmt.Println("\nthe first one says it was made at", born.Format("2006-01-02 15:04:05.000"), "UTC")
	fmt.Println("and the clock says it is now      ", time.Now().UTC().Format("2006-01-02 15:04:05.000"), "UTC")
	fmt.Println("version:", id.Version(), "variant:", id.Variant())
}
