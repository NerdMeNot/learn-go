// What Time() says about a version 7 UUID, and about a version 4 one.
package main

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

func main() {
	v7 := uuid.MustParse("018f3a5c-7d3e-7b1a-8c5d-2f6e9a4b7c10")
	v4 := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	for _, id := range []uuid.UUID{v7, v4} {
		sec, nsec := id.Time().UnixTime()
		fmt.Printf("%s  version %d  Time() says %s\n",
			id, id.Version(), time.Unix(sec, nsec).UTC().Format("2006-01-02 15:04:05 MST"))
	}
}
