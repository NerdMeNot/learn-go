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
	fmt.Println("today      Monday()   Sunday()")
	for day := 14; day <= 21; day++ {
		t := time.Date(2026, time.December, day, 15, 0, 0, 0, london)
		n := now.With(t)
		fmt.Printf("%-10s %-10s %s\n",
			t.Format("Mon 2 Jan"), n.Monday().Format("Mon 2 Jan"), n.Sunday().Format("Mon 2 Jan"))
	}
}
