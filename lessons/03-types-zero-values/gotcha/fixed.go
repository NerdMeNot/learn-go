package main

import "fmt"

type Plan struct {
	Name string
	Days int32 // stored as a 32-bit INT column in the database
}

func main() {
	p := Plan{Name: "monthly", Days: 30}
	ms := int64(p.Days) * 24 * 60 * 60 * 1000 // convert first, then multiply
	fmt.Println("trial length in ms:", ms)
}
