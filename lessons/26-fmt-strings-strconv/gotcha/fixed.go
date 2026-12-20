package main

import "fmt"

// Celsius is a temperature. Its String method makes fmt print it as "21.5°C".
type Celsius float64

func (c Celsius) String() string {
	return fmt.Sprintf("%v°C", float64(c)) // a plain float64 has no String method
}

func main() {
	t := Celsius(21.5)
	fmt.Println("now:", t)
}
