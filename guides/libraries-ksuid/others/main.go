// One ID from each library, then four of each made a little over a second apart.
package main

import (
	"fmt"
	"log"
	"slices"
	"time"

	"github.com/google/uuid"
	gonanoid "github.com/matoous/go-nanoid/v2"
	"github.com/oklog/ulid/v2"
	"github.com/rs/xid"
	"github.com/segmentio/ksuid"
)

func main() {
	makers := []struct {
		name string
		make func() string
	}{
		{"google/uuid v7", func() string {
			id, err := uuid.NewV7()
			if err != nil {
				log.Fatal(err)
			}
			return id.String()
		}},
		{"ulid", func() string { return ulid.Make().String() }},
		{"xid", func() string { return xid.New().String() }},
		{"ksuid", func() string { return ksuid.New().String() }},
		{"nanoid", func() string {
			id, err := gonanoid.New()
			if err != nil {
				log.Fatal(err)
			}
			return id
		}},
	}

	made := make([][]string, len(makers))
	for round := 0; round < 4; round++ {
		if round > 0 {
			time.Sleep(1100 * time.Millisecond)
		}
		for i, m := range makers {
			made[i] = append(made[i], m.make())
		}
	}

	fmt.Printf("%-15s %-38s %6s  %s\n", "library", "an ID", "length", "four, 1.1s apart, sorted as text in the order made?")
	for i, m := range makers {
		first := made[i][0]
		fmt.Printf("%-15s %-38s %6d  %v\n", m.name, first, len(first), slices.IsSorted(made[i]))
	}
}
