package main

import "fmt"

type Cents int // a new type, stored like an int

func (c Cents) String() string {
	return fmt.Sprintf("$%d.%02d", c/100, c%100)
}

func main() {
	price := Cents(1250)
	fmt.Println(price)
	fmt.Println(price + Cents(99))
}
