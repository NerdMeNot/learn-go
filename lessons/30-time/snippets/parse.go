package main

import (
	"fmt"
	"time"
)

func main() {
	t, err := time.Parse("2006-01-02 15:04", "2026-11-28 15:30")
	fmt.Println(t, err) // no zone in the text: the result is UTC

	t, err = time.Parse(time.RFC3339, "2026-11-28T15:30:00+05:30")
	fmt.Println(t, err) // the offset in the text is kept

	paris, _ := time.LoadLocation("Europe/Paris")
	t, err = time.ParseInLocation("2006-01-02 15:04", "2026-11-28 15:30", paris)
	fmt.Println(t, err)
	fmt.Println("in UTC:", t.UTC())

	_, err = time.Parse("2006-01-02", "28/11/2026")
	fmt.Println("error:", err)
}
