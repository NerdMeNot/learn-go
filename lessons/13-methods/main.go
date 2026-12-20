package main

import "fmt"

// Celsius is a named type built on float64. Any type you name in your
// package can have methods, not only structs.
type Celsius float64

func (c Celsius) Fahrenheit() float64 { return float64(c)*9/5 + 32 }

type Counter struct {
	name string
	n    int
}

// A value receiver gets a copy of the Counter: fine for reading.
func (c Counter) Describe() string { return fmt.Sprintf("%s=%d", c.name, c.n) }

// A pointer receiver gets the Counter's address, so it can change it.
func (c *Counter) Add(k int) { c.n += k }

func main() {
	boiling := Celsius(100)
	fmt.Println("boiling:", boiling.Fahrenheit())

	c := Counter{name: "visits"}
	c.Add(2) // Go passes &c for you
	c.Add(3)
	fmt.Println("counter:", c.Describe())
}
