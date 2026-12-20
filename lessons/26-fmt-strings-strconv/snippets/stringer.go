package main

import "fmt"

type Weekday int

func (d Weekday) String() string {
	return [...]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}[d]
}

type Meeting struct {
	Title string
	Day   Weekday
}

func main() {
	d := Weekday(2)
	fmt.Println(d)                    // Println uses String
	fmt.Printf("%v %s %q\n", d, d, d) // so do %v, %s and %q
	fmt.Printf("%d\n", d)             // %d is a number verb: String is not called

	m := Meeting{"standup", 1}
	fmt.Printf("%+v\n", m) // fields that are Stringers print with String
}
