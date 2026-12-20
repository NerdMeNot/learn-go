// Backfill: give a lot of old records the ID they "would have had", all stamped with the same second.
package main

import (
	"fmt"
	"time"

	"github.com/rs/xid"
)

func main() {
	created := time.Date(2020, 3, 14, 15, 9, 26, 0, time.UTC)

	const limit = 1 << 24 // the counter has 3 bytes: 16,777,216 values
	first := xid.NewWithTime(created)
	fmt.Println("ID number 1:         ", first)

	var last xid.ID
	for range limit {
		last = xid.NewWithTime(created)
	}
	fmt.Println("ID number", limit+1, ":", last)
	fmt.Println("the same ID?          ", first == last)
}
