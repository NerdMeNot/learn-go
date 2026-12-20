// Four events, made out of order. Sort the IDs as plain text and see what happens.
package main

import (
	"fmt"
	"log"
	"sort"
	"time"

	"github.com/segmentio/ksuid"
)

func main() {
	start := time.Date(2027, 3, 1, 9, 0, 0, 0, time.UTC)

	var ids []string
	for _, minutes := range []int{30, 0, 10, 20} {
		id, err := ksuid.NewRandomWithTime(start.Add(time.Duration(minutes) * time.Minute))
		if err != nil {
			log.Fatal(err)
		}
		ids = append(ids, id.String())
	}

	fmt.Println("as made:")
	show(ids)

	sort.Strings(ids)
	fmt.Println("\nsorted as plain text:")
	show(ids)

	id, err := ksuid.Parse(ids[0])
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("\ntaking the first one apart:")
	fmt.Println("  string   ", id)
	fmt.Println("  raw bytes", len(id.Bytes()))
	fmt.Println("  timestamp", id.Timestamp())
	fmt.Println("  time     ", id.Time().UTC().Format("2006-01-02 15:04:05"))
	fmt.Printf("  payload   %X\n", id.Payload())
}

func show(ids []string) {
	for _, s := range ids {
		id, err := ksuid.Parse(s)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(" ", s, id.Time().UTC().Format("15:04"))
	}
}
