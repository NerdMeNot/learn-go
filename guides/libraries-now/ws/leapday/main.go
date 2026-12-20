package main

import (
	"fmt"
	"time"

	"github.com/jinzhu/now"
)

const layout = "Mon 2 Jan 2006"

func main() {
	for _, year := range []int{2027, 2028} {
		t := time.Date(year, time.June, 1, 9, 0, 0, 0, time.UTC)
		p, err := now.With(t).Parse("02-29")
		fmt.Printf("%d: Parse(\"02-29\")    -> %s, %v\n", year, p.Format(layout), err)
	}

	t := time.Date(2027, time.June, 1, 9, 0, 0, 0, time.UTC)
	_, err := now.With(t).Parse("02-30")
	fmt.Println("2027: Parse(\"02-30\")    ->", err)
	_, err = now.With(t).Parse("2027-02-29")
	fmt.Println("2027: Parse(\"2027-02-29\") ->", err)
	_, err = time.Parse("2006-01-02", "2027-02-29")
	fmt.Println("time.Parse says:", err)
}
