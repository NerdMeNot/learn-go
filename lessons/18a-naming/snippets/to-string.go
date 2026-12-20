package main

import "fmt"

type Temp struct{ Celsius float64 }

// ToString formats the temperature for people.
func (t Temp) ToString() string {
	return fmt.Sprintf("%.1f°C", t.Celsius)
}

func main() {
	t := Temp{Celsius: 21.5}
	fmt.Println("in the kitchen:", t)
}
