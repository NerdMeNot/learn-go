package main

import (
	"fmt"
	"time"
)

func main() {
	a := time.Date(2026, time.November, 28, 15, 30, 0, 0, time.UTC)
	b := a.In(time.FixedZone("CET", 60*60)) // the same instant, shown in another zone

	fmt.Println(a)
	fmt.Println(b)
	fmt.Println("a == b:", a == b)
	fmt.Println("a.Equal(b):", a.Equal(b))

	seen := map[time.Time]bool{a: true}
	fmt.Println("b in a map keyed by a:", seen[b])
}
