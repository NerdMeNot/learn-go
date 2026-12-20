package main

import (
	"fmt"
	"time"
	_ "time/tzdata"

	"github.com/jinzhu/now"
)

func main() {
	london, err := time.LoadLocation("Europe/London")
	if err != nil {
		panic(err)
	}
	t := time.Date(2026, time.December, 18, 15, 4, 5, 0, london)
	n := now.With(t)
	fmt.Println("it is", t.Format("Mon 2 Jan 2006 15:04"))

	for _, s := range []string{"2027", "2027-10", "10-13", "14", "12:20", "02/03/2027", "13/03/2027", "18 Dec 2026", "tomorrow"} {
		p, err := n.Parse(s)
		if err != nil {
			fmt.Printf("%-14q error: %v\n", s, err)
			continue
		}
		fmt.Printf("%-14q %s\n", s, p.Format("Mon 2 Jan 2006 15:04"))
	}

	// Monday, Sunday, MustParse and Between take a string too, and have no error to return.
	defer func() { fmt.Println("recovered:", recover()) }()
	n.Monday("99:99")
}
