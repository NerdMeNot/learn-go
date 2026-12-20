// Fields of different number types are converted the way a Go conversion would do it.
package main

import (
	"fmt"

	"github.com/jinzhu/copier"
)

type Reading struct {
	ID    int
	Count int64
	Price float64
	Level int
}

type Report struct {
	ID    string
	Count int32
	Price int
	Level int8
}

func main() {
	reading := Reading{ID: 65, Count: 5_000_000_000, Price: 9.99, Level: 300}

	var report Report
	err := copier.Copy(&report, &reading)
	fmt.Printf("%+v\nerr = %v\n", report, err)
}
