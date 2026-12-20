package main

import (
	"fmt"
	"time"
)

func main() {
	d := 2*time.Hour + 45*time.Minute
	fmt.Println("as an integer:", int64(d), "nanoseconds")
	fmt.Println("half:", d/2, "rounded to the hour:", d.Round(time.Hour))
	fmt.Println("small:", 1500*time.Microsecond, 250*time.Millisecond)

	seconds := 1.5
	fmt.Println("from a float:", time.Duration(seconds*float64(time.Second)))

	p, err := time.ParseDuration("1h15m30s")
	fmt.Println("parsed:", p, err)
	_, err = time.ParseDuration("3 days")
	fmt.Println("error:", err)
}
