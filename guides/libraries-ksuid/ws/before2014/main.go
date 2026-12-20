// Importing old orders: two from before May 2014, two after.
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/segmentio/ksuid"
)

func main() {
	created := []time.Time{
		time.Date(2012, time.June, 1, 12, 0, 0, 0, time.UTC),
		time.Date(2013, time.December, 24, 9, 30, 0, 0, time.UTC),
		time.Date(2015, time.March, 2, 8, 15, 0, 0, time.UTC),
		time.Date(2016, time.July, 19, 17, 45, 0, 0, time.UTC),
	}

	var ids []ksuid.KSUID
	fmt.Println("order created      the ID says")
	for _, t := range created {
		id, err := ksuid.NewRandomWithTime(t)
		if err != nil {
			log.Fatal(err)
		}
		ids = append(ids, id)
		fmt.Printf("%s   %s\n", t.Format("2006-01-02"), id.Time().UTC().Format("2006-01-02"))
	}

	ksuid.Sort(ids)
	fmt.Println("\nafter ksuid.Sort:")
	for _, id := range ids {
		fmt.Println(" ", id.Time().UTC().Format("2006-01-02"))
	}
}
